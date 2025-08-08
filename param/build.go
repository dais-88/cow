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

// Package param provides validation, conversion, and action implementations for slide content.
// Based on the text data, image data, and layout name obtained from the read package,
// it determines the appropriate task type and checks whether the number and content of text and image data are valid as parameters.
// This package also implements the action functions that are executed by the action package.

// build.go
// This file contains the main function to build Route, Rest, and Task objects from SlideContent.
// It aggregates errors from the creation of these objects and returns them for further processing.

package param

import (
	"cow/read"
)

// buildTaskComponents creates Route, Rest, and Task objects for a slide and aggregates their errors.
func buildTaskComponents(sldCont *read.SlideContent) (*Route, *Rest, Task, error) {
	route, routeErr := newRoute(sldCont)
	rest, restErr := newRest(sldCont)
	task, taskErr := newTask[sldCont.TaskType](sldCont)

	err := taskErrJoin[sldCont.TaskType](routeErr, restErr, taskErr)
	if err != nil {
		return &Route{}, &Rest{}, nil, err
	}

	return route, rest, task, nil
}
