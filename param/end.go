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

// end.go
//
// This file processes the End task.

package param

import (
	"cow/read"
	"fmt"
)

// end represents the "End" task type, which marks the completion of all tasks.
type end struct{}

// endParamCount returns the expected number of text boxes and images for the End task.
func endParamCount() paramCount {
	return paramCount{
		txBox: 1,
		image: 0,
	}
}

// endParamIndex returns the indices for common elements on the End task.
// All indices are set to noIndex since End does not require these elements.
func endParamIndex() paramIndex {
	return paramIndex{
		title:  noIndex,
		next:   noIndex,
		branch: noIndex,
		rest:   noIndex,
	}
}

// endBranchTag is an empty string since the End task does not have a branch tag.
const endBranchTag = ""

// newEnd creates a new end task instance. Always returns an empty error slice.
func newEnd(sldCont *read.SlideContent) (Task, []error) {
	return &end{}, []error{}
}

// endErrJoin aggregates errors for the End task type. Always returns nil as End does not produce errors.
func endErrJoin(routeErr [3]error, restErr error, taskErr []error) error {
	return nil
}

// Action displays a completion message indicating all tasks are finished.
func (e end) Action(isReverse bool) bool {

	fmt.Println("--- END ---")
	return true

}
