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
// This file defines functions for generating error messages used within the read package.
// It centralizes error handling logic to ensure consistency and clarity across the package.

package read

import "fmt"

// jointLayoutNames formats a slice of layout names into a single string, separated by commas and enclosed in single quotes.
// The result is prefixed with "layout name: ".
func jointLayoutNames(layouts []string) string {
	layoutList := ""
	for _, layout := range layouts {
		layoutList += fmt.Sprintf("'%s', ", layout)
	}
	layoutList = layoutList[:len(layoutList)-2] // Remove trailing comma and space

	return fmt.Sprintf("Layout name(s): %s", layoutList)
}
