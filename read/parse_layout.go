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

// parse_layout.go
//
// This file provides functionality to extract layout names from slides.
// It parses .pptx slide data to identify and retrieve the names of slide layouts.

package read

import (
	"cow/errkit"
	"cow/tasktype"
	"encoding/xml"
	"errors"
)

// elemSlideLayout represents the structure of a slide layout XML file under `ppt/slideLayouts/slideLayout[0-9]+.xml`.
type elemSldLayout struct {
	XMLName xml.Name `xml:"http://schemas.openxmlformats.org/presentationml/2006/main sldLayout"`
	CSld    elemCSld `xml:"http://schemas.openxmlformats.org/presentationml/2006/main cSld"`
}

// elemCSld holds the name attribute for a slide layout.
type elemCSld struct {
	XMLName xml.Name `xml:"http://schemas.openxmlformats.org/presentationml/2006/main cSld"`
	Name    string   `xml:"name,attr"`
}

// parseSlideLayouts parses slide layout XML files and returns a map from layout file names to layout names.
// Returns an error if required layouts are missing or if extra layouts are found.
func parseSlideLayouts(layoutFiles pptxFileMap) (map[string]string, error) {
	foundLayout := make(map[string]string)
	layoutCheckList := make(map[string]bool)
	extraLayout := []string{}
	missingLayout := []string{}
	var errLog []error

	for _, key := range tasktype.DefaultLayoutNames() {
		layoutCheckList[key] = false
	}

	for key, value := range layoutFiles {
		var elemSldLo elemSldLayout

		err := xml.Unmarshal(value.Bytes(), &elemSldLo)
		if err != nil {
			return nil, errkit.List("read_01")
		}

		layoutName := elemSldLo.CSld.Name

		_, ok := layoutCheckList[layoutName]
		if !ok {
			extraLayout = append(extraLayout, layoutName)
		} else {
			layoutCheckList[layoutName] = true
		}

		foundLayout[key] = layoutName
	}

	if len(extraLayout) > 0 {
		err := errkit.MdErr{
			Paragraph: errkit.Heading,
			Detail:    jointLayoutNames(extraLayout),
			Err:       errkit.List("read_layout_01"),
		}
		errLog = append(errLog, err)
	}

	for key, flag := range layoutCheckList {
		if !flag {
			missingLayout = append(missingLayout, key)
		}
	}

	if len(missingLayout) > 0 {
		err := errkit.MdErr{
			Paragraph: errkit.Heading,
			Detail:    jointLayoutNames(missingLayout),
			Err:       errkit.List("read_layout_02"),
		}
		errLog = append(errLog, err)
	}

	if errLog != nil {
		return nil, errors.Join(errLog...)
	}

	return foundLayout, nil
}
