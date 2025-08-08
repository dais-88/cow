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

// route.go
//
// This file implements logic to determine the sequential flow between slides.
// It analyzes task transitions to identify the route or order of progression.

package param

import (
	"cow/errkit"
	"cow/read"
	"cow/tasktype"
	"errors"
)

// Route holds navigation and relationship information for a taxk.
// It contains the title, next and branch guideposts, and the task type.
type Route struct {
	Title     string            // Title for the task
	Next      string            // Information about the next task
	Branch    string            // Information about the branch task
	BranchTag string            // Tag for the branch guidepost
	TaskType  tasktype.TaskType // Task type
}

// Destination represents a navigation point (such as next or branch) in a task.
type Destination struct {
	Tag  string // Tag name for the guidepost (e.g., "Next", "Branch")
	Name string // Name or value of the guidepost
}

// newRoute creates a Route struct from a SlideContent, extracting and validating
// the title, next, and branch information. Returns the Route and an array of errors.
func newRoute(sldCont *read.SlideContent) (*Route, [3]error) {
	var err error
	var errLog [3]error
	index := taskParamIndex[sldCont.TaskType]

	// Extract and validate title.
	var title string
	if index.title != noIndex {
		title, err = checkTitle(sldCont.Text[index.title])
		if err != nil {
			errLog[0] = errkit.MdErr{
				Paragraph: errkit.SubHeading,
				Detail:    tagAndValue("Title", sldCont.Text[index.title].Value),
				Err:       err,
			}
		}
	} else {
		title = "Complete"
	}

	// Extract and validate next guidepost.
	next := ""
	if index.next != noIndex {
		next, err = checkNext(sldCont.Text[index.next], title)
		if err != nil {
			errLog[1] = errkit.MdErr{
				Paragraph: errkit.SubHeading,
				Detail:    tagAndValue("Next", sldCont.Text[index.next].Value),
				Err:       err,
			}
		}
	}

	// Extract and validate branch guidepost.
	branch := ""
	branchTag := taskBranchTag[sldCont.TaskType]
	if index.branch != noIndex {
		branch, err = checkBranch(sldCont.Text[index.branch], title, next)
		if err != nil {
			errLog[2] = errkit.MdErr{
				Paragraph: errkit.SubHeading,
				Detail:    tagAndValue(branchTag, sldCont.Text[index.branch].Value),
				Err:       err,
			}
		}
	}

	route := Route{
		Title:     title,
		Next:      next,
		Branch:    branch,
		BranchTag: branchTag,
		TaskType:  sldCont.TaskType,
	}

	return &route, errLog
}

// checkTitle validates the title text for a task.
// Returns the title string if valid, or an error if invalid.
// Checks for empty value, forbidden characters, unwanted links, and trailing whitespace.
func checkTitle(text read.Text) (string, error) {
	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	errLog := make([]error, 0, 2)

	// Title should not have a link.
	if text.LinkType != read.NoLink {
		errLog = append(errLog, errkit.List("param_link_01"))
	}

	// Title should not end with a whitespace.
	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))
	}

	if len(errLog) != 0 {
		return "", errors.Join(errLog...)
	}

	return text.Value, nil
}

// checkNext validates the next guidepost text for a task.
// Returns the next guidepost name if valid, or an error if invalid.
// Checks for empty value, inappropriate link types, and trailing whitespace.
func checkNext(text read.Text, title string) (string, error) {
	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	if text.Value == title {
		return "", errkit.List("param_route_01")
	}

	errLog := make([]error, 0, 2)

	switch text.LinkType {
	case read.NoLink:
		// valid
	case read.InvalidLink:
		errLog = append(errLog, errkit.List("param_link_02"))
	case read.SlideLink:
		// valid
	case read.MailLink:
		errLog = append(errLog, errkit.List("param_link_04"))
	case read.FileLink, read.WebLink:
		errLog = append(errLog, errkit.List("param_link_03"))
	}

	// Next name should not end with a whitespace.
	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))
	}

	if len(errLog) != 0 {
		return "", errors.Join(errLog...)
	}

	return text.Value, nil
}

// checkBranch validates the branch guidepost text for a task.
// Returns the branch guidepost name if valid, or an error if invalid.
// Checks for empty value, inappropriate link types, and trailing whitespace.
func checkBranch(text read.Text, title string, next string) (string, error) {
	if text.Value == "" {
		return "", errkit.List("param_value_01")
	}

	if text.Value == title {
		return "", errkit.List("param_route_01")
	}

	if text.Value == next {
		return "", errkit.List("param_route_02")
	}

	errLog := make([]error, 0, 2)

	switch text.LinkType {
	case read.NoLink:
		// valid
	case read.InvalidLink:
		errLog = append(errLog, errkit.List("param_link_02"))
	case read.SlideLink:
		// valid
	case read.MailLink:
		errLog = append(errLog, errkit.List("param_link_04"))
	case read.FileLink, read.WebLink:
		errLog = append(errLog, errkit.List("param_link_03"))
	}

	// Branch name should not end with a whitespace.
	if hasTrailingWhitespace(text.Value) {
		errLog = append(errLog, errkit.List("param_value_02"))
	}

	if len(errLog) != 0 {
		return "", errors.Join(errLog...)
	}

	return text.Value, nil
}
