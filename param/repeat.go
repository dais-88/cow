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

// repeat.go
//
// This file processes the Repeat task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"strconv"
)

// repeat represents the "Repeat" task type, which repeats a set of actions a specified number of times.
type repeat struct {
	times int // Number of times to repeat
	index int // Current repeat index
}

// repeatParamCount returns the expected number of text boxes and images for the Repeat task.
func repeatParamCount() paramCount {
	return paramCount{
		txBox: 5,
		image: 0,
	}
}

// repeatParamIndex returns the indices for common elements on the Repeat task.
func repeatParamIndex() paramIndex {
	return paramIndex{
		title:  4,
		next:   1,
		branch: 0,
		rest:   2,
	}
}

// repeatBranchTag is the tag used for the branch element on the Repeat task.
const repeatBranchTag = "Break"

// newRepeat creates a new repeat task instance from the slide content.
// It validates the repeat count input and returns the repeat task and any validation errors.
func newRepeat(sldCont *read.SlideContent) (Task, []error) {

	multiError := make([]error, 1)

	times, err := checkIndex(sldCont.Text[3])
	if err != nil {
		multiError[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Times", sldCont.Text[3].Value),
			Err:       err,
		}
	}

	r := repeat{
		times: times,
		index: 0,
	}

	return &r, multiError

}

// checkIndex validates the repeat count input for the repeat task.
// Returns the repeat count as an integer if valid, or an error if invalid.
func checkIndex(text read.Text) (int, error) {

	if text.Value == "" {
		return 0, errkit.List("param_value_01")
	}

	errLog := make([]error, 0, 2)

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	var intValue int

	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))

	} else {

		iv, err := strconv.Atoi(text.Value)
		if err != nil {
			errLog = append(errLog, errkit.List("param_repeat_01"))
		} else if iv < 2 || 20 < iv {
			errLog = append(errLog, errkit.List("param_repeat_02"))
		}

		intValue = iv
	}

	if len(errLog) != 0 {
		return 0, errors.Join(errLog...)
	}

	return intValue, nil

}

// repeatErrJoin aggregates errors for the Repeat task type.
// Returns a single error that combines all relevant errors for the repeat task.
func repeatErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

	var multiErr [4]error

	// title
	multiErr[0] = routeErr[0]

	// text
	multiErr[1] = taskErr[0]

	// next
	multiErr[2] = routeErr[1]

	// branch
	multiErr[3] = routeErr[2]

	return errors.Join(multiErr[:]...)

}

// Action executes the repeat task by managing the repeat count and index.
// Returns true if the task should continue repeating, or false if the repeat count has been reached.
func (r *repeat) Action(isReverse bool) bool {
	flag := true

	if !isReverse {
		r.index = 0
	} else {
		r.index++
		if r.index == r.times {
			flag = false
		}
	}

	return flag
}
