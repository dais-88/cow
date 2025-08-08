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

// Package action provides functionality to run a series of tasks in order.

package action

import (
	"cow/analysis"
	"cow/errkit"
	"cow/param"

	"github.com/go-vgo/robotgo"
)

// Action executes the sequence of tasks according to the adjacency list produced by static analysis.
// It returns nil if all tasks complete successfully.
// If the mouse is moved intentionally during execution, it returns an error and stops immediately.
func Action(rest []param.Rest, task []param.Task, adjList analysis.AdjacencyList) error {

	i := 0
	taskNo := 0
	isReverse := false

	for {

		flag := task[i].Action(isReverse)

		x0, y0 := robotgo.Location()
		rest[i].Sleep()
		x1, y1 := robotgo.Location()

		if x0 != x1 || y0 != y1 {
			err := errkit.MdErr{
				Paragraph: errkit.Heading,
				Detail:    slideAndTaskNumber(i, taskNo),
				Err:       errkit.List("action_01"),
			}
			return err
		}

		var newIndex int
		if flag {
			newIndex = adjList[i][0] // next destination index
		} else {
			newIndex = adjList[i][1] // branch destination index
		}

		if i < newIndex {
			isReverse = false
		} else {
			isReverse = true
		}

		i = newIndex
		if i == -1 {
			break
		}

		taskNo++
	}

	return nil
}
