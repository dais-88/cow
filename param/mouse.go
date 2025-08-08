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

// mouse.go
//
// This file processes the Mouse task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"image"
	"strings"

	"github.com/go-vgo/robotgo"
	"github.com/vcaesar/bitmap"
)

// mouse represents a mouse task, holding the target area image and click type.
type mouse struct {
	area  image.Image // Image area to locate the click position
	click string      // Mouse click type ("left", "center", "right", "double", "none")
}

// mouseParamCount returns the expected number of text boxes and images for the Mouse task.
func mouseParamCount() paramCount {
	return paramCount{
		txBox: 5,
		image: 1,
	}
}

// mouseParamIndex returns the indices for common elements on the Mouse task.
func mouseParamIndex() paramIndex {
	return paramIndex{
		title:  4,
		next:   1,
		branch: 0,
		rest:   2,
	}
}

// mouseBranchTag is the tag used for the branch element on the Mouse task.
const mouseBranchTag = "Missing"

// newMouse creates a new mouse task instance from the slide content.
// It validates the click input and returns the mouse task and any validation errors.
func newMouse(sldCont *read.SlideContent) (Task, []error) {

	errLog := make([]error, 1)

	click, err := checkClick(sldCont.Text[3])
	if err != nil {
		errLog[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Click", sldCont.Text[3].Value),
			Err:       err,
		}
	}

	area := sldCont.Image[0]

	m := mouse{
		area:  area,
		click: click,
	}

	return &m, errLog

}

// checkClick validates the click input for the mouse task.
// Returns the normalized click string and any validation errors.
func checkClick(text read.Text) (string, error) {

	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	errLog := make([]error, 0, 2)

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	value := strings.ToLower(text.Value)

	if hasTrailingWhitespace(value) {
		errLog = append(errLog, errkit.List("param_value_02"))

	} else {
		clickType := []string{"left", "center", "right", "double", "none"}
		exit := contains(clickType, value)
		if !exit {
			errLog = append(errLog, errkit.List("param_mouse_01"))
		}
	}

	if len(errLog) != 0 {
		return "", errors.Join(errLog...)
	}

	return value, nil

}

// mouseErrJoin aggregates errors for the Mouse task type.
// Returns a single error that combines all relevant errors for the mouse task.
func mouseErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

	var errLog [4]error

	// title
	errLog[0] = routeErr[0]

	// click
	errLog[1] = taskErr[0]

	// rest
	errLog[2] = restErr

	// next
	errLog[3] = routeErr[1]

	return errors.Join(errLog[:]...)
}

// Action executes the mouse task by moving the cursor to the target area and clicking the specified click.
// Returns true if the action was performed successfully.
func (m mouse) Action(isReverse bool) bool {

	bit := robotgo.ToCBitmap(robotgo.ImgToBitmap(m.area))

	fx, fy := bitmap.Find(bit)
	if fx == -1 && fy == -1 {
		return false
	}

	x := fx + m.area.Bounds().Max.X/2
	y := fy + m.area.Bounds().Max.Y/2

	robotgo.Move(x, y)

	robotgo.MilliSleep(100)

	switch m.click {
	case "none":
		// do nothing
	case "double":
		robotgo.Click("left", true)
	default:
		robotgo.Click(m.click)
	}

	robotgo.MilliSleep(100)

	return true
}
