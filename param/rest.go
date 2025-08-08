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

// rest.go
//
// This file processes Pause settings for each task.

package param

import (
	"cow/errkit"
	"cow/read"
	"errors"
	"strconv"
	"time"
)

// Rest represents a pause or wait action, holding the duration in seconds.
type Rest struct {
	thousandth float64 // Duration of the pause in seconds
}

// newRest creates a new Rest instance from the slide content.
// It extracts and validates the pause duration from the slide's text.
// Returns a Rest instance and any validation error.
func newRest(sldCont *read.SlideContent) (*Rest, error) {

	index := taskParamIndex[sldCont.TaskType]

	if index.rest == noIndex {
		return &Rest{thousandth: 0.0}, nil
	}

	thousandth, err := checkPause(sldCont.Text[index.rest])
	if err != nil {
		return nil, errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    tagAndValue("Pause", sldCont.Text[index.rest].Value),
			Err:       err,
		}
	}

	return &Rest{thousandth: thousandth}, nil

}

// checkPause validates the pause duration text for the Rest task.
// Returns the duration as a float64 if valid, or an error if invalid.
func checkPause(text read.Text) (float64, error) {

	if text.Value == "" {
		return 0.0, errkit.List("param_value_01")
	}

	errLog := make([]error, 0, 2)

	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	var floatValue float64
	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))

	} else {
		fv, err := strconv.ParseFloat(text.Value, 64)

		if err != nil {
			errLog = append(errLog, errkit.List("param_rest_01"))
		} else {
			if fv < 0.0 || 60.0 < fv {
				errLog = append(errLog, errkit.List("param_rest_02"))
			}
		}

		floatValue = fv
	}

	if len(errLog) != 0 {
		return 0.0, errors.Join(errLog...)
	}

	return floatValue, nil

}

// Sleep pauses execution for the duration specified in the Rest instance.
func (r Rest) Sleep() {
	duration := time.Duration(r.thousandth) * time.Second
	time.Sleep(duration)
}
