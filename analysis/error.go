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
// This file collects and manages errors detected during analysis.

package analysis

import (
	"cow/errkit"
	"errors"
)

// blockErr holds lists of errors for a block, including errors related to the source, next, branch, and operation.
type blockErr struct {
	source, next, branch, operation []error
}

// jointErrs aggregates all errors for a single block.
// It wraps each error list with context information (source, next, branch, operation) and joins them into a single error.
// Returns a combined error for the block, or nil if no errors exist.
func (be blockErr) jointErrs(source block, target target, operation operation) error {
	var errs [4]error

	if be.source != nil {
		errs[0] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    source.String(),
			Err:       errors.Join(be.source...),
		}
	}

	if be.next != nil {
		errs[1] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    target.next.String(),
			Err:       errors.Join(be.next...),
		}
	}

	if be.branch != nil {
		errs[2] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    target.branch.String(),
			Err:       errors.Join(be.branch...),
		}
	}

	if be.operation != nil {
		errs[3] = errkit.MdErr{
			Paragraph: errkit.SubHeading,
			Detail:    operation.String(),
			Err:       errors.Join(be.operation...),
		}
	}

	return errors.Join(errs[:]...)
}

// jointErrs aggregates all errors collected during the analysis process for all blocks.
// It wraps each block's errors with block information and joins all blocks' errors into a single error.
// Returns a single error representing all issues found, or nil if no errors exist.
func (p processor) jointErrs(sources []block, targets []target, operations []operation) error {

	errLogJoin := make([]error, p.sldCount)

	for _, i := range p.blockIndex {

		errJ := p.errLog[i].jointErrs(sources[i], targets[i], operations[i])

		if errJ != nil {
			errLogJoin[i] = errkit.MdErr{
				Paragraph: errkit.Heading,
				Detail:    errkit.SlideNumber(i),
				Err:       errJ,
			}
		}

	}

	return errors.Join(errLogJoin...)

}
