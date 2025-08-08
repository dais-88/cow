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
// This file provides error message generators used by the action package.

package action

import "fmt"

// slideAndTaskNumber returns the slide number and task count as "Slide No.n, task count is tCount".
func slideAndTaskNumber(n int, t int) string {
	return fmt.Sprintf("slide No.%d, task No.%d", n+1, t+1)
}
