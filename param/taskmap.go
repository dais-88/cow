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

// taskmap.go
//
// This file defines a variable that maps each task to its corresponding handler function.
// It provides a centralized mapping for executing task-specific logic.

package param

import (
	"cow/read"
	"cow/tasktype"
)

// paramCount holds the expected and actual counts of text boxes and images for a slide.
type paramCount struct {
	txBox int
	image int
}

// paramIndex stores indices for common slide elements such as title, next slide, branch, etc.
type paramIndex struct {
	title  int
	next   int
	branch int
	rest   int
}

// factory defines a function type that creates a Task from a SlideContent and returns any errors.
type factory func(sldCont *read.SlideContent) (Task, []error)

// errJoin defines a function type for joining multiple error sources into a single error.
type errJoin func(routeErr [3]error, restErr error, taskErr []error) error

// noIndex is used to indicate that a target does not exist.
const noIndex = -1

// Task is an interface that represents a slide task with an Action method.
type Task interface {
	Action(bool) bool
}

// taskParamCount maps each TaskType to its expected number of text boxes and images.
// This is used for validation when parsing slide content.
var taskParamCount = map[tasktype.TaskType]paramCount{
	tasktype.Start:    startParamCount(),
	tasktype.End:      endParamCount(),
	tasktype.Print:    printParamCount(),
	tasktype.Mouse:    mouseParamCount(),
	tasktype.Write:    writeParamCount(),
	tasktype.Keyboard: keyboardParamCount(),
	tasktype.Repeat:   repeatParamCount(),
	tasktype.Open:     openParamCount(),
}

// taskParamIndex maps each TaskType to the indices of common elements (title, next, branch, rest) in the task.
// This helps extract the correct text elements for each task type.
var taskParamIndex = map[tasktype.TaskType]paramIndex{
	tasktype.Start:    startParamIndex(),
	tasktype.End:      endParamIndex(),
	tasktype.Print:    printParamIndex(),
	tasktype.Mouse:    mouseParamIndex(),
	tasktype.Write:    writeParamIndex(),
	tasktype.Keyboard: keyboardParamIndex(),
	tasktype.Repeat:   repeatParamIndex(),
	tasktype.Open:     openParamIndex(),
}

// taskBranchTag maps each TaskType to the tag used for the branch element on the task.
// If a task type does not use a branch, the tag is an empty string or a default value.
var taskBranchTag = map[tasktype.TaskType]string{
	tasktype.Start:    startBranchTag,
	tasktype.End:      endBranchTag,
	tasktype.Print:    printBranchTag,
	tasktype.Mouse:    mouseBranchTag,
	tasktype.Write:    writeBranchTag,
	tasktype.Keyboard: keyboardBranchTag,
	tasktype.Repeat:   repeatBranchTag,
	tasktype.Open:     openBranchTag,
}

// newTask maps each TaskType to its corresponding factory function.
// Each factory function creates a Task instance from slide content and returns any validation errors.
var newTask = map[tasktype.TaskType]factory{
	tasktype.Start:    newStart,
	tasktype.End:      newEnd,
	tasktype.Print:    newPrint,
	tasktype.Mouse:    newMouse,
	tasktype.Write:    newWrite,
	tasktype.Keyboard: newKeyboard,
	tasktype.Repeat:   newRepeat,
	tasktype.Open:     newOpen,
}

// taskErrJoin maps each TaskType to its corresponding error aggregation function.
// Each function combines errors from different sources (route, rest, task) for the task type.
var taskErrJoin = map[tasktype.TaskType]errJoin{
	tasktype.Start:    startErrJoin,
	tasktype.End:      endErrJoin,
	tasktype.Print:    printErrJoin,
	tasktype.Mouse:    mouseErrJoin,
	tasktype.Write:    writeErrJoin,
	tasktype.Keyboard: keyboardErrJoin,
	tasktype.Repeat:   repeatErrJoin,
	tasktype.Open:     openErrJoin,
}
