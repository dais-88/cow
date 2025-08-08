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

// flow.go
//
// This file checks for invalid back edges targeting a loop header from outside the loop.
// For example, if blocks 3 -> 4 -> 5 -> 3 form a loop with a normal exit 3 -> 6,
// the file ensures that no back edge like 7 -> 3 (from outside the loop) exists.
// This helps maintain the structural correctness of loop constructs in control flow analysis.

package analysis

import (
	"cow/errkit"
)

// extendedBackEdge embeds the backEdge structure and adds the target block index.
// If the block indicated by the back edge's flag from the source also forms a back edge,
// the target will be set to the final destination block reached by recursively following those back edges.
type extendedBackEdge struct {
	backEdge
	target int // Index of the target block
}

// newExtendedBackEdge creates and returns a new edge with the specified source, target, and flag.
func newExtendedBackEdge(be backEdge, t int) extendedBackEdge {
	return extendedBackEdge{backEdge: be, target: t}
}

// backFlow analyzes back edges in the control flow graph to detect invalid references targeting loop headers from outside the loop.
// It builds the back edge flow and checks for structural correctness.
func (p *processor) backEdgeFlow(adjList AdjacencyList, backEdges []backEdge) {
	extendedBackEdge := p.buildExtendedBackEdge(adjList, backEdges)
	p.checkExtendedBackEdge(adjList, extendedBackEdge)
}

// buildExtendedBackEdge constructs a list of back edges by tracing sources and targets in the adjacency list.
// It skips already checked edges and updates indices and flags as needed.
func (p *processor) buildExtendedBackEdge(adjList AdjacencyList, backEdges []backEdge) []extendedBackEdge {
	var extendedBackEdges []extendedBackEdge
	skipIndex := make(map[int]bool)

	for i := len(backEdges) - 1; i >= 0; i-- {
		sourceIndex := backEdges[i].source
		targetFlag := backEdges[i].flag

		// Back edge already checked; skipping
		if skipIndex[sourceIndex] {
			continue
		}

		for {
			targetLoopSource := adjList[sourceIndex][targetFlag]
			targetLoopBranch := adjList[targetLoopSource][brFlag]

			// break if loop next target is back edge
			if targetLoopSource < targetLoopBranch {
				break
			}

			// update index and flag
			sourceIndex = targetLoopSource
			targetFlag = brFlag

			skipIndex[targetLoopSource] = true
		}

		extendedBackEdges = append(extendedBackEdges, newExtendedBackEdge(backEdges[i], adjList[sourceIndex][targetFlag]))
	}

	return extendedBackEdges
}

// checkExtendedBackEdge validates that back edges do not target loop headers from outside the loop range.
// If an invalid back edge is found, it logs an error for the corresponding block and edge type.
func (p *processor) checkExtendedBackEdge(adjList AdjacencyList, extendedBackEdges []extendedBackEdge) {
	for i := len(extendedBackEdges) - 1; i >= 0; i-- {

		sourceIndex := extendedBackEdges[i].source
		targetIndex := extendedBackEdges[i].target

		// if target whose loop blosk targeted by back edge is out of range of loop
		if adjList[targetIndex][brFlag] <= sourceIndex {
			switch extendedBackEdges[i].flag {
			case nxFlag:
				p.errLog[sourceIndex].next = append(p.errLog[sourceIndex].next, errkit.List("analysis_flow_01"))
			case brFlag:
				p.errLog[sourceIndex].branch = append(p.errLog[sourceIndex].branch, errkit.List("analysis_flow_01"))
			}
		}
	}
}
