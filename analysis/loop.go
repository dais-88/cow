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

// loop.go
//
// This file verifies that each loop header is correctly referenced by both forward and back edges.
// It ensures the structural validity of loop constructs in control flow analysis.

package analysis

import (
	"cow/errkit"
)

// checkReferencedLoopHeaders validates that each loop header is properly referenced by both forward and back edges.
// For each loop header, it checks if there is a forward edge and a back edge.
// If a required edge is missing, it logs an error for that block.
func (p *processor) checkReferencedLoopHeaders(operations []operation, forwardEdgeSet, backEdgeSet edgeTarget) {
	for _, i := range p.blockIndex {
		if operations[i] == Loop {
			if !forwardEdgeSet[i] {
				p.errLog[i].operation = append(p.errLog[i].operation, errkit.List("analysis_loop_01"))
			}

			if !backEdgeSet[i] {
				p.errLog[i].operation = append(p.errLog[i].operation, errkit.List("analysis_loop_02"))
			}
		}
	}
}
