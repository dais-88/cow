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

// validate.go
//
// This file contains the validation logic for task parameters.
// It checks the layout and argument counts for each task

package param

import (
	"cow/errkit"
	"cow/read"
	"cow/tasktype"
	"errors"
	"fmt"
)

// checkLayout validates the layout and argument counts for a task.
func checkLayout(sldCont *read.SlideContent, pos slidePosition) error {
	err := checkTaskType(sldCont.TaskType, pos)
	if err != nil {
		return errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    fmt.Sprintf("%s", sldCont.TaskType),
			Err:       err,
		}
	}

	// Check text and image counts.
	actual := paramCount{txBox: len(sldCont.Text), image: len(sldCont.Image)}
	expected := taskParamCount[sldCont.TaskType]

	errLog := make([]error, 0, 2)
	err = checkTextBox(expected.txBox, actual.txBox)
	if err != nil {
		err = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    txBoxCount(expected.txBox, actual.txBox),
			Err:       err,
		}
		errLog = append(errLog, err)
	}

	err = checkImage(expected.image, actual.image)
	if err != nil {
		detail := imageCount(expected.image, actual.image)
		err = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    detail,
			Err:       err,
		}
		errLog = append(errLog, err)
	}

	if len(errLog) != 0 {
		return errors.Join(errLog...)
	}

	return nil
}

// checkTaskType validates whether the given TaskType is valid for the specified slide position.
func checkTaskType(tType tasktype.TaskType, pos slidePosition) error {
	if pos == first && tType != tasktype.Start {
		return errkit.List("param_tasktype_01")
	}

	if pos != first && tType == tasktype.Start {
		return errkit.List("param_tasktype_02")
	}

	if pos == last && tType != tasktype.End {
		return errkit.List("param_tasktype_03")
	}

	if pos != last && tType == tasktype.End {
		return errkit.List("param_tasktype_04")
	}

	return nil
}

// checkTextBox checks whether the expected and actual text box counts match.
func checkTextBox(expected int, actual int) error {
	if expected != actual {
		return errkit.List("param_count_01")
	}
	return nil
}

// checkImage checks whether the expected and actual image counts match.
func checkImage(expected int, actual int) error {
	if expected != actual {
		return errkit.List("param_count_02")
	}
	return nil
}
