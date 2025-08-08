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

package param

import (
	"cow/errkit"
	"cow/read"
	"cow/tasktype"
	"errors"
)

type slidePosition int

const (
	first  slidePosition = iota // first slide
	middle                      // middle slide
	last                        // last slide
)

// Param validates and converts a slice of SlideContent into Route, Rest, and Task slices.
// Returns an error if any validation fails.
func Param(sldConts []read.SlideContent, sldCount int) ([]Route, []Rest, []Task, error) {
	routes := make([]Route, sldCount)
	rests := make([]Rest, sldCount)
	tasks := make([]Task, sldCount)
	errLog := make([]error, sldCount)

	taskCount := 0
	pos := last

	for i := sldCount - 1; i >= 0; i-- {
		route := &Route{
			TaskType: tasktype.Note,
		}

		rest := &Rest{}
		var task Task
		var err error

		if i == 0 {
			pos = first // first slide
		}

		if !sldConts[i].CommentOut && sldConts[i].TaskType != tasktype.Note {
			err = checkLayout(&sldConts[i], pos)
			if err != nil {
				err = errkit.MdErr{
					Paragraph: errkit.Heading,
					Detail:    errkit.SlideNumber(i),
					Err:       err,
				}
			} else {
				route, rest, task, err = buildTaskComponents(&sldConts[i])
				if err != nil {
					err = errkit.MdErr{
						Paragraph: errkit.Heading,
						Detail:    errkit.SlideNumber(i),
						Err:       err,
					}
				}
			}
			taskCount++
			pos = middle // middle slide
		}

		routes[i] = *route
		rests[i] = *rest
		tasks[i] = task
		errLog[i] = err
	}

	if taskCount < 3 {
		err := errkit.MdErr{
			Paragraph: errkit.Heading,
			Detail:    totalTaskCount(taskCount),
			Err:       errkit.List("param_01"),
		}
		return []Route{}, []Rest{}, []Task{}, err
	}

	err := errors.Join(errLog...)
	if err != nil {
		return []Route{}, []Rest{}, []Task{}, err
	}

	return routes, rests, tasks, nil
}
