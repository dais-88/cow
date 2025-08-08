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

// stringutil.go
//
// This file provides helper functions for string manipulation in the param package.

package param

import "unicode"

// contains returns true if target is found in group.
func contains(group []string, target string) bool {
	for _, element := range group {
		if target == element {
			return true
		}
	}
	return false
}

// hasTrailingWhitespace returns true if the last character of the string is a whitespace character.
func hasTrailingWhitespace(text string) bool {
	lastRune := []rune(text)[len([]rune(text))-1]
	return unicode.IsSpace(lastRune)
}
