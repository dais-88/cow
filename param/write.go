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

// write.go
//
// This file processes the Write task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"

	"github.com/go-vgo/robotgo"
)

// write represents the "Write" task type, which types a specified text string.
type write struct {
	writingText string // The text to be typed
}

// writeParamCount returns the expected number of text boxes and images for the Write task.
func writeParamCount() paramCount {
	return paramCount{
		txBox: 4,
		image: 0,
	}
}

// writeParamIndex returns the indices for common elements on the Write task.
func writeParamIndex() paramIndex {
	return paramIndex{
		title:  3,
		next:   0,
		branch: noIndex,
		rest:   1,
	}
}

// writeBranchTag is an empty string since the Write task does not have a branch tag.
const writeBranchTag = ""

// newWrite creates a new write task instance from the slide content.
// It validates the text input and returns the write task and any validation errors.
func newWrite(sldCont *read.SlideContent) (Task, []error) {

	errLog := make([]error, 1)

	writingText, err := checkWritingText(sldCont.Text[2])
	if err != nil {
		errLog[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Text", sldCont.Text[2].Value),
			Err:       err,
		}
	}

	w := write{writingText: writingText}

	return &w, errLog

}

// checkWritingText validates the text input for the write task.
// Returns the text string if valid, or an error if invalid.
func checkWritingText(text read.Text) (string, error) {

	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	if text.LinkType != read.NoLink {
		return "", errkit.List("param_link_01")
	}

	return text.Value, nil

}

// writeErrJoin aggregates errors for the Write task type.
// Returns a single error that combines all relevant errors for the write task.
func writeErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

	var errLog [4]error

	// title
	errLog[0] = routeErr[0]

	// text
	errLog[1] = taskErr[0]

	// rest
	errLog[2] = restErr

	// next
	errLog[3] = routeErr[1]

	return errors.Join(errLog[:]...)

}

// Action executes the write task by typing the specified text string.
// Returns true after typing the text.
func (w write) Action(isReverse bool) bool {
	robotgo.TypeStr(w.writingText)
	return true
}
