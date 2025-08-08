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

// parse_relationship.go
//
// This file processes relationship information for each slide in a .pptx file.
// It determines how slides are linked to layout definitions, images, and other related resources.

package read

import (
	"cow/errkit"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strings"
)

// slideRelationships holds the layout, image references, and relationship attributes for a slide's .rels file.
type slideRelationships struct {
	layout  string                      // The layout file name referenced by the slide.
	images  []string                    // List of image file names referenced by the slide.
	relAttr map[string]relationshipAttr // Map of relationship IDs to their attributes.
}

// relationshipAttr holds the target and targetMode attributes for a relationship in a .rels file.
type relationshipAttr struct {
	target     string // The target of the relationship (e.g., image path, hyperlink URL).
	targetMode string // The mode of the target (e.g., "External").
}

// elemRelationships represents the root element of a .rels file located under
// ppt/slides/_rels/slide[n].xml.rels in a PPTX package. It contains a list of
// relationships that define external or internal dependencies for a slide, such as images or hyperlinks.
type elemRelationships struct {
	XMLName      xml.Name           `xml:"http://schemas.openxmlformats.org/package/2006/relationships Relationships"`
	Relationship []elemRelationship `xml:"Relationship"`
}

// elemRelationship represents a single <Relationship> element in a .rels file.
// Each relationship specifies an external or internal target (e.g., image, media, hyperlink)
// and the nature of the relationship.
type elemRelationship struct {
	XMLName    xml.Name `xml:"Relationship"`
	Id         string   `xml:"Id,attr"`
	Type       string   `xml:"Type,attr"`
	Target     string   `xml:"Target,attr"`
	TargetMode string   `xml:"TargetMode,attr"`
}

// parseSlideRelationships parses the .rels files for each slide to extract image, hyperlink, and layout information.
// Returns a slice of slideRelationships, one for each slide.
func parseSlideRelationships(layoutList pptxFileMap, sldCount int) ([]slideRelationships, error) {
	sldNXRels := make([]slideRelationships, sldCount)

	for i := 0; i < sldCount; i++ {
		var elmRels elemRelationships
		key := fmt.Sprintf("slide%d.xml.rels", i+1)

		err := xml.Unmarshal(layoutList[key].Bytes(), &elmRels)
		if err != nil {
			return nil, errkit.List("read_01")
		}

		sldNXRels[i].relAttr = make(map[string]relationshipAttr)
		sldNXRels[i].relAttr[""] = *newRelAttr()
		sldNXRels[i].relAttr[noHyperlinkId] = *newRelAttr()

		const typeHead = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"

		for _, rel := range elmRels.Relationship {
			relType := strings.Replace(rel.Type, typeHead, "", 1)

			switch relType {
			case "image":
				baseName := filepath.Base(rel.Target)
				sldNXRels[i].images = append(sldNXRels[i].images, baseName)
			case "hyperlink":
				fallthrough
			case "slide":
				sldNXRels[i].relAttr[rel.Id] = relationshipAttr{
					target:     rel.Target,
					targetMode: rel.TargetMode,
				}
			case "slideLayout":
				baseName := filepath.Base(rel.Target)
				sldNXRels[i].layout = baseName
			}
		}
	}
	return sldNXRels, nil
}

// newRelAttr creates and returns a new relationshipAttr with default values.
func newRelAttr() *relationshipAttr {
	return &relationshipAttr{
		target:     "",
		targetMode: "",
	}
}
