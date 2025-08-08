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

// adjacency.go
//
// This file generates the adjacency list that defines the execution order of block.

package analysis

import (
	"cow/errkit"
)

// noIndex is used to indicate that a target does not exist.
const noIndex = -1

// flag represents the second index in the adjacency list
type flag int

const (
	nxFlag flag = 0 // next index
	brFlag flag = 1 // branch index
)

// AdjacencyList represents the adjacency list for blocks, where each entry contains indices for next and branch destinations.
type AdjacencyList [][2]int

func newAdjacencyList(n int) AdjacencyList {
	adjList := make(AdjacencyList, n)
	for i := 0; i < n; i++ {
		adjList[i] = [2]int{noIndex, noIndex} // initialize
	}
	return adjList
}

// buildAdjacencyList constructs an adjacency list.
// For each block, it determines the indices of the next and branch destinations.
// If a destination does not exist, the index is set to noIndex.
func (p *processor) buildAdjacencyList(targets []target, operations []operation, titleMap map[string]int) AdjacencyList {

	adjList := newAdjacencyList(p.sldCount)

	for i := 0; i < p.sldCount; i++ {
		if operations[i] == Exit || operations[i] == Skip {
			adjList[i] = [2]int{noIndex, noIndex} // no next or branch for exit or skip
			continue
		}

		index, err := p.unresolvedReference(titleMap, targets[i].next.name)
		if err != nil {
			p.errLog[i].next = append(p.errLog[i].next, err)
		}
		adjList[i][nxFlag] = index // next destination index

		if operations[i] != Conditional && operations[i] != Loop {
			continue
		}
		index, err = p.unresolvedReference(titleMap, targets[i].branch.name)
		if err != nil {
			p.errLog[i].branch = append(p.errLog[i].branch, err)
		}
		adjList[i][brFlag] = index // branch destination index
	}

	return adjList
}

// unresolvedReference returns the index of the target block from the title map.
// If the target name does not exist in the map, it returns noIndex and an error.
func (p processor) unresolvedReference(titleMap map[string]int, targetName string) (int, error) {
	value, ok := titleMap[targetName]
	if !ok {
		return noIndex, errkit.List("analysis_adjacency_01")
	}
	return value, nil
}
