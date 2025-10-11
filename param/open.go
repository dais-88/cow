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

// open.go
//
// This file processes the Open task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// open represents the "Open" task type, which opens a file or URL.
type open struct {
	path string // Path to the file or URL to open
}

// openParamCount returns the expected number of text boxes and images for the Open task.
func openParamCount() paramCount {
	return paramCount{
		txBox: 5,
		image: 0,
	}
}

// openParamIndex returns the indices for common elements on the Open task.
func openParamIndex() paramIndex {
	return paramIndex{
		title:  4,
		next:   1,
		branch: 0,
		rest:   2,
	}
}

// openBranchTag is the tag used for the branch element on the Open task.
const openBranchTag = "Unavailable"

// newOpen creates a new open task instance from the slide content.
// It validates the path input and returns the open task and any validation errors.
func newOpen(sldCont *read.SlideContent) (Task, []error) {
	errLog := make([]error, 1)

	path, err := checkPath(sldCont.Text[3])
	if err != nil {
		errLog[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Path", path),
			Err:       err,
		}
	}

	o := open{path: path}

	return &o, errLog

}

// checkPath validates the path input for the open task.
// Returns the normalized path string and any validation errors.
func checkPath(text read.Text) (string, error) {

	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	value := ""

	switch text.LinkType {
	case read.NoLink:
		value = text.Value
	case read.InvalidLink:
		return "", errkit.List("param_link_02")
	case read.SlideLink:
		return text.Path, errkit.List("param_link_05")
	case read.MailLink:
		return text.Path, errkit.List("param_link_04")
	case read.FileLink:
		fallthrough
	case read.WebLink:
		value = text.Path
	}

	return value, nil

}

// openErrJoin aggregates errors for the Open task type.
// Returns a single error that combines all relevant errors for the open task.
func openErrJoin(routeErr [3]error, restErr error, taskErr []error) error {
	var errLog [5]error

	// title
	errLog[0] = routeErr[0]

	// text
	errLog[1] = taskErr[0]

	// rest
	errLog[2] = restErr

	// next
	errLog[3] = routeErr[1]

	// branch
	errLog[4] = routeErr[2]

	return errors.Join(errLog[:]...)

}

// Action executes the open task by opening the specified file or URL.
// Returns true if the action was performed successfully.
func (o open) Action(isReverse bool) bool {

	var cmd *exec.Cmd

	// If the path is a file, check existence and open it with the default application.
	if !strings.HasPrefix(o.path, "http://") && !strings.HasPrefix(o.path, "https://") {

		_, err := os.Stat(o.path)
		if err != nil {
			return false
		}

		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", o.path)
		case "linux":
			cmd = exec.Command("xdg-open", o.path)
		case "darwin":
			cmd = exec.Command("open", o.path)
		}

		// If the path is a URL, check accessibility and open it with the default browser.
	} else {

		_, err := http.Get(o.path)
		if err != nil {
			return false
		}

		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("explorer", o.path)
		case "linux":
			cmd = exec.Command("xdg-open", o.path)
		case "darwin":
			cmd = exec.Command("open", o.path)
		}
	}

	cmd.Run()

	return true
}
