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

// block.go
//
// This file defines the core data structures for representing code blocks
// and control flow units within the analysis package.

package analysis

import "cow/tasktype"

// block represents a code block, identified by its name and tag.
type block struct {
	name string // Name of the block
	tag  string // Tag of the block
}

// target holds the next and branch destinations for a block.
type target struct {
	next   block // Next block destination
	branch block // Branch block destination
}

// operation defines the type of operation for a block, such as Enter, Exit, Loop, etc.
type operation int

const (
	Enter       operation = iota // Start of the flow
	Exit                         // End of the flow
	Loop                         // Loop header
	Conditional                  // Conditional branch
	Skip                         // Skipped or note block
	General                      // General operation
)

// newBlock creates and returns a new block with the specified name and tag.
func newBlock(name, tag string) block {
	return block{name: name, tag: tag}
}

// newTarget creates and returns a new target with the specified next and branch blocks.
func newTarget(next, branch block) target {
	return target{next: next, branch: branch}
}

// newOperation maps a TaskType to an operation and returns the corresponding operation value.
func newOperation(tType tasktype.TaskType) operation {
	switch tType {
	case tasktype.Start:
		return Enter
	case tasktype.End:
		return Exit
	case tasktype.Repeat:
		return Loop
	case tasktype.Mouse, tasktype.Open:
		return Conditional
	case tasktype.Note:
		return Skip
	default:
		return General
	}
}

// String returns a string representation of the block in the format "tag: name".
func (b block) String() string {
	return b.tag + ": " + b.name
}

// String returns a string representation of the operation in the format "operation: <type>".
func (o operation) String() string {
	var opText string

	switch o {
	case Enter:
		opText = "Enter"
	case Exit:
		opText = "Exit"
	case Loop:
		opText = "Loop"
	case Conditional:
		opText = "Conditional"
	case Skip:
		opText = "Skip"
	case General:
		opText = "General"
	}

	return "operation: " + opText
}
