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

// print.go
//
// This file processes the Print task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"fmt"
)

// print represents the "Print" task type, which displays a message to the user.
type print struct {
	message string // The message to be printed
}

// printParamCount returns the expected number of text boxes and images for the Print task.
func printParamCount() paramCount {
	return paramCount{
		txBox: 4,
		image: 0,
	}
}

// printParamIndex returns the indices for common elements on the Print task.
func printParamIndex() paramIndex {
	return paramIndex{
		title:  3,
		next:   0,
		branch: noIndex,
		rest:   1,
	}
}

// printBranchTag is an empty string since the Print task does not have a branch tag.
const printBranchTag = ""

// newPrint creates a new print task instance from the slide content.
// It validates the message input and returns the print task and any validation errors.
func newPrint(sldCont *read.SlideContent) (Task, []error) {
	errLogor := make([]error, 1)

	message, err := checkPrintText(sldCont.Text[2])
	if err != nil {
		errLogor[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Message", sldCont.Text[2].Value),
			Err:       err,
		}
	}

	p := print{
		message: message,
	}

	return &p, errLogor

}

// checkPrintText validates the message text for the print task.
// Returns the message string if valid, or an error if invalid.
func checkPrintText(text read.Text) (string, error) {

	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	if text.LinkType != read.NoLink {
		return "", errkit.List("param_link_01")
	}

	return text.Value, nil

}

// printErrJoin aggregates errors for the Print task type.
// Returns a single error that combines all relevant errors for the print task.
func printErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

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

// Action executes the print task by displaying the message to the user.
// Returns true after printing the message.
func (p print) Action(isReverse bool) bool {
	fmt.Println(p.message)
	return true
}
