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

// Package defines the types of tasks used in the application.
// This package provides a simple enumeration of task types such as Start, End, Print, Mouse, Write, Keyboard, Repeat, Open, and Note.
// It also includes a String method for converting task types to their string
package tasktype

// TaskType represents a type of task type
type TaskType int

const (
	Start TaskType = iota
	End
	Print
	Mouse
	Write
	Keyboard
	Repeat
	Open
	Note
)

// String returns the string representation of the TaskType.
func (t TaskType) String() string {
	var ttText string

	switch t {
	case Start:
		ttText = "Start"
	case End:
		ttText = "End"
	case Print:
		ttText = "Print"
	case Mouse:
		ttText = "Mouse"
	case Write:
		ttText = "Write"
	case Keyboard:
		ttText = "Keyboard"
	case Repeat:
		ttText = "Repeat"
	case Open:
		ttText = "Open"
	case Note:
		ttText = "Note"
	}

	return "task type: " + ttText
}

// NewTaskType returns the TaskType corresponding to the given layout name.
// Returns an error if the layout name is not recognized.
func NewTaskType(layoutName string) TaskType {
	var tType TaskType

	switch layoutName {
	case "Start":
		tType = Start
	case "End":
		tType = End
	case "Print":
		tType = Print
	case "Mouse":
		tType = Mouse
	case "Write":
		tType = Write
	case "Keyboard":
		tType = Keyboard
	case "Repeat":
		tType = Repeat
	case "Open":
		tType = Open
	case "Note":
		tType = Note
	}

	return tType
}

func DefaultLayoutNames() []string {
	return []string{
		"Start",
		"End",
		"Print",
		"Mouse",
		"Write",
		"Keyboard",
		"Repeat",
		"Open",
		"Note",
	}
}
