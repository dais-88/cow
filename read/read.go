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

// Package read provides functions to read, unzip, and parse PPTX files.
// It extracts XML data, retrieves text and image information,
// and prepares the data for further processing.

package read

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// pptxContent holds the parsed contents of a PPTX file, including slide XML data,
// relationship files, layout mappings, and embedded images.
// This struct is used to group arguments for the newSlideContent function.
type pptxContent struct {
	sldNXml   []slideTextData        // Parsed XML data for each slide
	xmlRels   []slideRelationships   // Relationship files for each slide
	sldLayout map[string]string      // Mapping of slide layouts
	images    map[string]image.Image // Embedded images in the PPTX
}

// Read is the entry point for reading a PPTX file.
// It unzips the file, parses the XML data, and retrieves text and image information.
// Returns a slice of SlideContent, the slide count, and an error if any.
func Read(pptx string) ([]SlideContent, int, error) {
	files, err := extractPptxFiles(pptx)
	if err != nil {
		return nil, 0, err
	}

	sldNXml, sldCount, err := parseSlideTexts(files.slides)
	if err != nil {
		return nil, 0, err
	}

	xmlRels, err := parseSlideRelationships(files.relationships, sldCount)
	if err != nil {
		return nil, 0, err
	}

	sldLayout, err := parseSlideLayouts(files.layouts)
	if err != nil {
		return nil, 0, err
	}

	images, err := decodePptxImages(files.media)
	if err != nil {
		return nil, 0, err
	}

	pCont := pptxContent{
		sldNXml:   sldNXml,
		xmlRels:   xmlRels,
		sldLayout: sldLayout,
		images:    images,
	}

	sldConts := buildSlideContent(pCont, sldCount)

	return sldConts, sldCount, nil
}
