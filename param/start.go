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

// start.go
//
// This file processes the Start task.

package param

import (
	"cow/read"
	"errors"
	"fmt"
)

// start represents the "Start" task type, which marks the beginning of the task sequence.
type start struct {
	title string // The title of the start task
}

// startParamCount returns the expected number of text boxes and images for the Start task.
func startParamCount() paramCount {
	return paramCount{
		txBox: 3,
		image: 0,
	}
}

// startParamIndex returns the indices for common elements on the Start task.
func startParamIndex() paramIndex {
	return paramIndex{
		title:  1,
		next:   0,
		branch: noIndex,
		rest:   noIndex,
	}
}

// startBranchTag is an empty string since the Start task does not have a branch tag.
const startBranchTag = ""

// newStart creates a new start task instance from the slide content.
// Returns the start task and an empty error slice.
func newStart(sldCont *read.SlideContent) (Task, []error) {
	s := start{title: sldCont.Text[1].Value}
	return &s, []error{}
}

// startErrJoin aggregates errors for the Start task type.
// Returns a single error that combines all relevant errors for the start task.
func startErrJoin(routeErr [3]error, restErr error, taskErr []error) error {

	var errLog [2]error

	// title
	errLog[0] = routeErr[0]

	// next
	errLog[1] = routeErr[1]

	return errors.Join(errLog[:]...)

}

// Action executes the start task by displaying a start message.
// Returns true after printing the message.
func (s start) Action(isReverse bool) bool {
	fmt.Println("--- START ---")
	return true
}
