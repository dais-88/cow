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

// error.go
//
// This file provides error message generators for use in the param package.

package param

import (
	"fmt"
)

// totalTaskCount returns the total task count formatted as "total task count: n".
func totalTaskCount(n int) string {
	return fmt.Sprintf("Total task count: %d", n)
}

// tagAndValue returns the tag and value formatted as "tag: 'value'".
func tagAndValue(t string, v string) string {
	return fmt.Sprintf("%s: '%s'", t, v)
}

// txBoxCount returns a message about the expected and actual number of text boxes.
func txBoxCount(exCount int, acCount int) string {
	return fmt.Sprintf("The number of text boxes, expected: %d, actual: %d", exCount, acCount)
}

// imageCount returns a message about the expected and actual number of images.
func imageCount(exCount int, acCount int) string {
	return fmt.Sprintf("The number of images, expected: %d, actual: %d", exCount, acCount)
}
