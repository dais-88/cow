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

// Package errkit provides error handling utilities for the application.
// It loads error messages from a JSON file, formats errors with contextual information,
// and offers helper functions for generating consistent error messages throughout the codebase.

package errkit

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

//go:embed error_message.json
var errorMessageJson []byte

// errList holds the error messages loaded from the JSON file.
var errList map[string]string

// init initializes the package by loading error messages from the error_message.json file into errList.
// It panics if the file cannot be opened or parsed.
func init() {
	err := json.Unmarshal(errorMessageJson, &errList)
	if err != nil {
		panic("failed to decode JSON from error_message.json")
	}
}

// List returns an error corresponding to the given error code from errList.
func List(code string) error {
	message := errList[code]
	return errors.New(message)
}

// paragraph represents the heading level for error messages.
type paragraph int

const (
	Heading    paragraph = iota // Top-level heading
	SubHeading                  // Sub-heading
)

// MdErr represents a markdown-formatted error with a heading, detail, and underlying error.
type MdErr struct {
	Paragraph paragraph // Heading level
	Detail    string    // Error detail message
	Err       error     // Underlying error
}

// Error returns the formatted error message for MdErr.
func (m MdErr) Error() string {
	var symbol string

	switch m.Paragraph {
	case Heading:
		symbol = "# "
	case SubHeading:
		symbol = "## "
	}

	return fmt.Sprintf("%s%s\n%v", symbol, m.Detail, m.Err)
}

// SlideNumber returns the slide number formatted as "Slide No.n".
func SlideNumber(n int) string {
	return fmt.Sprintf("slide No.%d", n+1)
}
