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

// edge.go
//
// This file checks control flow edges to ensure that loop headers and back edges
// are correctly structured and consistent.

package analysis

import (
	"cow/errkit"
)

// edgeTarget represents whether each block is targeted by any edge.
type edgeTarget []bool

// newEdgeTarget creates and returns an edgeTarget slice of the specified length, initialized to false.
func newEdgeTarget(n int) edgeTarget {
	et := make(edgeTarget, n)
	for i := 0; i < n; i++ {
		et[i] = false
	}
	return et
}

// backEdge represents the source index and edge flag for a back edge in the control flow graph.
type backEdge struct {
	source int  // Index of the source block
	flag   flag // Type of edge (next or branch)
}

// newBackEdge creates and returns a new backEdge with the specified source index and edge flag.
func newBackEdge(s int, f flag) backEdge {
	return backEdge{source: s, flag: f}
}

// buildEdgeTarget constructs sets of forward and back edges for all tasks based on adjacency and operation information.
// It iterates through all tasks and assigns edges for both next and branch targets,
// returning the forward edge set, back edge set, and sources of back edges.
func (p *processor) buildEdgeTarget(adjList AdjacencyList, operations []operation) (edgeTarget, edgeTarget, []backEdge) {
	forwardEdgeTarget := newEdgeTarget(p.sldCount)
	backEdgeTarget := newEdgeTarget(p.sldCount)
	var backEdges []backEdge

	for _, i := range p.blockIndex {
		// next
		if adjList[i][nxFlag] != noIndex {

			// forward edge
			if i < adjList[i][nxFlag] {
				forwardEdgeTarget[adjList[i][nxFlag]] = true

				// back edge
			} else if i > adjList[i][nxFlag] {
				assignFlag := p.checkNextForLoop(i, adjList[i][nxFlag], operations)
				if assignFlag {
					backEdgeTarget[adjList[i][nxFlag]] = true
					backEdges = append(backEdges, newBackEdge(i, nxFlag))
				}
			}
		}

		// branch
		if adjList[i][brFlag] != noIndex {

			// forward edge
			if i < adjList[i][brFlag] {
				forwardEdgeTarget[adjList[i][brFlag]] = true

				// back edge
			} else if i > adjList[i][brFlag] {
				assignFlag := p.checkBranchForLoop(i, adjList[i][brFlag], operations)
				if assignFlag {
					backEdgeTarget[adjList[i][brFlag]] = true
					backEdges = append(backEdges, newBackEdge(i, brFlag))
				}
			}
		}
	}

	return forwardEdgeTarget, backEdgeTarget, backEdges
}

// checkNextForLoop validates the assignment of a back edge for a 'next' operation.
// Returns false and logs an error if the source is a loop header or the target is not a loop header.
func (p *processor) checkNextForLoop(sourceIndex, targetIndex int, operations []operation) bool {
	findNoErr := true

	if operations[sourceIndex] == Loop {
		p.errLog[sourceIndex].next = append(p.errLog[sourceIndex].next, errkit.List("analysis_edge_01"))
		findNoErr = false
	}

	if operations[targetIndex] != Loop {
		p.errLog[sourceIndex].next = append(p.errLog[sourceIndex].next, errkit.List("analysis_edge_02"))
		findNoErr = false
	}

	return findNoErr
}

// checkBranchForLoop validates the assignment of a back edge for a 'branch' operation.
// Returns false and logs an error if the target is not a loop header.
func (p *processor) checkBranchForLoop(sourceIndex, targetIndex int, operations []operation) bool {
	if operations[targetIndex] != Loop {
		p.errLog[sourceIndex].branch = append(p.errLog[sourceIndex].branch, errkit.List("analysis_edge_02"))
		return false
	}

	return true
}
