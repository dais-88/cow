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

// Package analysis provides static analysis utilities for validating block transitions and control flow.
// This package checks whether the order and connections between blocks are appropriate.
// In addition, "block" in the analysis package corresponds to "slide" in the read package and "task" in the param package.

package analysis

import "cow/param"

type processor struct {
	errLog     []blockErr // error log for each block
	sldCount   int        // total number of blocks
	blockIndex []int      // index of each block in the control flow graph
}

// newProcessor initializes a processor with the given block count and an empty error log.
func newProcessor(sldCount int) *processor {
	return &processor{
		errLog:     make([]blockErr, sldCount),
		sldCount:   sldCount,
		blockIndex: make([]int, 0, sldCount),
	}
}

// Analysis performs static control flow analysis on the given routes and block count.
// It builds the control flow graph, checks for unreachable blocks and loops, and aggregates any errors found.
// Returns an adjacency list representing block transitions, or an error if analysis fails.
func Analysis(routes []param.Route, sldCount int) (AdjacencyList, error) {

	p := newProcessor(sldCount)

	// Build the control flow graph.
	sources, targets, operations := p.graph(routes)

	// check connecting
	titleMap := p.buildTitleMap(sources)
	adjList := p.buildAdjacencyList(targets, operations, titleMap)
	p.unreferencedBlock(sources, operations, adjList)

	// Detect loops and reference relationships.
	forwardEdgeTarget, backEdgeTarget, backEdges := p.buildEdgeTarget(adjList, operations)
	p.checkReferencedLoopHeaders(operations, forwardEdgeTarget, backEdgeTarget)

	// Aggregate errors.
	err := p.jointErrs(sources, targets, operations)
	if err != nil {
		return nil, err
	}

	// Detect a back edge that falls outside the range of the for loop
	p.backEdgeFlow(adjList, backEdges)
	// Aggregate errors.
	err = p.jointErrs(sources, targets, operations)
	if err != nil {
		return nil, err
	}

	return adjList, nil
}
