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

// reference.go
//
// This file checks whether each block is referenced at least once by another block.
// It helps detect unreachable or orphaned blocks in the control flow.

package analysis

import (
	"cow/errkit"
)

// unreferencedBlock checks for blocks that are not referenced by any other block.
// If an unreferenced block is found (excluding Enter and Skip blocks), it logs an error for that block.
func (p *processor) unreferencedBlock(sources []block, operations []operation, adjList AdjacencyList) {
	for _, i := range p.blockIndex {
		if operations[i] == Enter {
			continue
		}
		p.findReference(i, adjList)
	}
}

// findReference determines whether the block at index i is referenced by any other block in the adjacency list.
func (p *processor) findReference(i int, adjList AdjacencyList) {
	for _, j := range p.blockIndex {
		if i == j {
			continue
		}
		if adjList[j][nxFlag] == i || adjList[j][brFlag] == i {
			return // found a valid reference
		}
	}
	p.errLog[i].source = append(p.errLog[i].source, errkit.List("analysis_reference_01"))
}
