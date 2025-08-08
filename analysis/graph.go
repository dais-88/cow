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

// graph.go
//
// This file transforms control flow data provided by the param package
// into an internal representation optimized for analysis and further processing.

package analysis

import "cow/param"

// graph processes the given routes and splits their fields into three separate slices for analysis.
// It generates a list of source blocks, target blocks (including next and branch information), and block kinds for each slide.
// These structures are used to facilitate static analysis of task transitions and control flow.
func (p *processor) graph(routes []param.Route) ([]block, []target, []operation) {
	sources := make([]block, p.sldCount)
	targets := make([]target, p.sldCount)
	operations := make([]operation, p.sldCount)

	for i := 0; i < p.sldCount; i++ {
		sources[i] = newBlock(routes[i].Title, "Title")

		next := newBlock(routes[i].Next, "Next")
		branch := newBlock(routes[i].Branch, routes[i].BranchTag)
		targets[i] = newTarget(next, branch)

		bk := newOperation(routes[i].TaskType)
		operations[i] = bk

		if bk != Skip {
			p.blockIndex = append(p.blockIndex, i)
		}
	}

	return sources, targets, operations
}
