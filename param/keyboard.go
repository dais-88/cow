// Copyright 2025 Dai Shibuya
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// keyboard.go
//
// This file processes the Keyboard task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"runtime"
	"strings"

	"github.com/go-vgo/robotgo"
)

// replaceKey normalizes key names for cross-platform compatibility.
// Converts common key aliases to their canonical names depending on the OS.
func replaceKey(key string) string {
	var converter = map[string]string{
		"esc": "escape",
	}

	switch runtime.GOOS {
	case "windows":
		converter["windows"] = "cmd"
		converter["del"] = "delete"
		converter["pgup"] = "page up"
		converter["pgdn"] = "page down"
	case "linux":
		converter["super"] = "cmd"
		converter["del"] = "delete"
	case "darwin":
		converter["command"] = "cmd"
		converter["option"] = "alt"
		converter["return"] = "enter"
		converter["control"] = "ctrl"
		converter["delete"] = "backspace" // On Mac, the delete key is handled as a backspace.
		converter["del"] = "backspace"
	}

	value, ok := converter[key]
	if ok {
		key = value
	}

	return key
}

// generalKeyList returns a list of all general keys that can be used for keyboard actions.
// The list includes characters, numbers, symbols, function keys, arrows, navigation, editing, and control keys.
// Keys commonly used based on the ANSI keyboard layout are supported.
// Keys that are not frequently used (such as Insert or Num Lock) are not supported.
func generalKeyList() []string {

	keyList := make([]string, 0, 95)

	var commonKeys = [89]string{
		// letter
		"a", "b", "c", "d", "e", "f", "g", "h", "i", "j",
		"k", "l", "m", "n", "o", "p", "q", "r", "s", "t",
		"u", "v", "w", "x", "y", "z",

		// number
		"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",

		// symbol
		// ANSI
		"!", "\"", "#", "$", "%", "&", "'", "(", ")", "*",
		"+", ",", "-", ".", "/", ":", ";", "<", "=", ">",
		"?", "@", "[", "\\", "]", "^", "_", "`", "{", "|",
		"}", "~",

		// function
		"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",

		// arrow
		"up", "down", "left", "right",

		// editing
		"backspace", "space", "enter",

		// control
		"escape", "tab",
	}

	keyList = append(keyList, commonKeys[:]...)

	switch runtime.GOOS {
	case "windows":
		keyList = append(keyList,
			// navigation
			"home", "end", "page up", "page down",
			// editing
			"delete",
			// meta
			"cmd",
		)
	case "linux":
		keyList = append(keyList, "cmd", "delete")
	case "darwin":
		// don't add any keys
	}

	return keyList
}

// modifierKeyList returns a list of modifier keys available.
// Modifier keys include ctrl, alt, shift, etc.
// The Fn key is handled at the hardware level, so it is not registered.
func modifierKeyList() []string {
	return []string{"ctrl", "alt", "shift", "cmd"}
}

// keyboard represents a keyboard task, holding the main key and up to two modifier keys.
type keyboard struct {
	mainKey   string
	modifiers [2]string
}

// keyboardParamCount returns the expected number of text boxes and images for the Keyboard task.
func keyboardParamCount() paramCount {
	return paramCount{
		txBox: 6,
		image: 0,
	}
}

// keyboardParamIndex returns the indices for common elements on the Keyboard task.
func keyboardParamIndex() paramIndex {
	return paramIndex{
		title:  5,
		next:   0,
		branch: noIndex,
		rest:   1,
	}
}

// keyboardBranchTag is empty because Keyboard slides do not have a branch tag.
const keyboardBranchTag = ""

// newKeyboard creates a new keyboard task instance from the slide content.
// Validates the key inputs and returns the keyboard task and any validation errors.
func newKeyboard(sldCont *read.SlideContent) (Task, []error) {

	errLog := make([]error, 3)

	key1, err := checkKey1(sldCont.Text[4])
	if err != nil {
		errLog[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Key1", sldCont.Text[4].Value),
			Err:       err,
		}
	}

	key2, err := checkKey2(sldCont.Text[3], key1)
	if err != nil {
		errLog[1] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Key2", sldCont.Text[3].Value),
			Err:       err,
		}
	}

	key3, err := checkKey3(sldCont.Text[2], key1, key2)
	if err != nil {
		errLog[2] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Key3", sldCont.Text[2].Value),
			Err:       err,
		}
	}

	k := keyboard{
		mainKey:   key1,
		modifiers: [2]string{key2, key3},
	}

	return &k, errLog

}

// checkKey1 validates the first key input (main key) for the keyboard task.
// Returns the normalized key string and any validation errors.
func checkKey1(text read.Text) (string, error) {

	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	errLog := make([]error, 0, 2)
	value := strings.ToLower(text.Value)
	value = replaceKey(value)

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))
	} else {
		if exit := contains(generalKeyList(), value); !exit {
			errLog = append(errLog, errkit.List("param_keyboard_01"))
		}
	}

	if len(errLog) != 0 {
		return value, errors.Join(errLog...)
	}

	return value, nil
}

// checkKey2 validates the second key input (first modifier) for the keyboard task.
// Returns the normalized key string and any validation errors.
func checkKey2(text read.Text, mainKey string) (string, error) {

	if text.Value == "" {
		return "", nil
	}

	errLog := make([]error, 0, 2)
	value := strings.ToLower(text.Value)
	value = replaceKey(value)

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	if hasTrailingWhitespace(value) {
		errLog = append(errLog, errkit.List("param_value_02"))

	} else {
		if exit := contains(modifierKeyList(), value); !exit {
			errLog = append(errLog, errkit.List("param_keyboard_02"))

		} else {
			if value == mainKey {
				errLog = append(errLog, errkit.List("param_keyboard_03"))
			}
		}

	}

	if len(errLog) != 0 {
		return value, errors.Join(errLog...)
	}

	return value, nil

}

// checkKey3 validates the third key input (second modifier) for the keyboard task.
// Returns the normalized key string and any validation errors.
func checkKey3(text read.Text, mainKey string, modifier1 string) (string, error) {

	if text.Value == "" {
		return "", nil
	}

	errLog := make([]error, 0, 4)
	value := strings.ToLower(text.Value)
	value = replaceKey(value)

	if modifier1 == "" {
		errLog = append(errLog, errkit.List("param_keyboard_04"))
	}

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	if hasTrailingWhitespace(value) {
		errLog = append(errLog, errkit.List("param_value_02"))

	} else {
		if exit := contains(modifierKeyList(), value); !exit {
			errLog = append(errLog, errkit.List("param_keyboard_02"))

		} else {
			if value == mainKey {
				errLog = append(errLog, errkit.List("param_keyboard_03"))
			}

			if value == modifier1 {
				errLog = append(errLog, errkit.List("param_keyboard_05"))
			}
		}
	}

	if len(errLog) != 0 {
		return value, errors.Join(errLog...)
	}

	return value, nil

}

// keyboardErrJoin aggregates errors for the Keyboard task type.
// Returns a single error that combines all relevant errors for the keyboard task.
func keyboardErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

	var errLog [6]error

	// title
	errLog[0] = routeErr[0]

	// key1
	errLog[1] = taskErr[0]

	// key2
	errLog[2] = taskErr[1]

	// key3
	errLog[3] = taskErr[2]

	// rest
	errLog[4] = restErr

	// next
	errLog[5] = routeErr[1]

	return errors.Join(errLog[:]...)
}

// Action executes the keyboard task by simulating a key press with optional modifiers.
// Returns true if the action was performed.
func (k keyboard) Action(isReverse bool) bool {

	robotgo.KeyTap(k.mainKey, k.modifiers[:])
	// When a modifier key is passed as an argument to KeyTap, it is not automatically released.
	// So you need to release it separately using KeyUp.
	robotgo.KeyUp(k.modifiers[0], k.modifiers[1])

	return true
}
