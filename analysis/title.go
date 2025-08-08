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

// title.go
//
// This file verifies the association between each block's title and its block number,
// and checks for duplicate titles across all blocks to ensure uniqueness.

package analysis

import (
	"cow/errkit"
)

// buildTitleMap constructs a map from block titles to their corresponding indices.
// It checks for duplicate titles and logs an error if any duplicates are found.
func (p *processor) buildTitleMap(sources []block) map[string]int {
	titleMap := make(map[string]int, p.sldCount)

	for _, i := range p.blockIndex {
		p.checkTitleDuplicate(i, titleMap, sources[i].name)
	}

	return titleMap
}

// checkTitleDuplicate checks whether the given title already exists in the title map.
func (p *processor) checkTitleDuplicate(i int, titleMap map[string]int, title string) {
	if _, ok := titleMap[title]; ok {
		p.errLog[i].source = append(p.errLog[i].source, errkit.List("analysis_title_01"))
	} else {
		titleMap[title] = i
	}
}
