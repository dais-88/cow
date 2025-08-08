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

// parameter.go
//
// This file converts data from the read package into a format that can be used by the param package.

package read

import (
	"cow/tasktype"
	"image"
	"strings"
)

// linkType defines the type of link associated with a text element in a PPTX slide.
type linkType int

const (
	NoLink      linkType = iota // No link present
	InvalidLink                 // Invalid or mixed link
	FileLink                    // File link (file:///)
	WebLink                     // Web link (http, https, etc.)
	SlideLink                   // Internal slide link
	MailLink                    // Mail link (mailto:)
)

// Text represents a text element extracted from a PPTX slide, including its value, link path, and link type.
type Text struct {
	Value    string   // The actual text content
	Path     string   // The link path (if any)
	LinkType linkType // The type of link
}

// SlideContent aggregates all information for a single slide, including text elements, images, and task type.
type SlideContent struct {
	CommentOut bool              // Whether the slide is commented out (show="0")
	TaskType   tasktype.TaskType // Task type determined by slide layout
	Text       []Text            // List of text elements on the slide
	Image      []image.Image     // List of images on the slide
}

// buildSlideContent constructs a slice of SlideContent, one for each slide, from the parsed PPTX content.
// Returns an error if any slide's task type cannot be determined.
func buildSlideContent(pCont pptxContent, sldCount int) []SlideContent {
	sldConts := make([]SlideContent, sldCount)

	for i := 0; i < sldCount; i++ {
		// Determine the task type for the slide based on its layout.
		sldConts[i].TaskType = tasktype.NewTaskType(pCont.sldLayout[pCont.xmlRels[i].layout])

		// Set comment out flag based on the "show" attribute.
		sldConts[i].CommentOut = pCont.sldNXml[i].show == "0"

		// Extract text elements for the slide.
		sldConts[i].Text = make([]Text, len(pCont.sldNXml[i].txBodyList))
		for j, txBody := range pCont.sldNXml[i].txBodyList {
			tx := buildText(txBody, pCont.xmlRels[i])
			sldConts[i].Text[j] = *tx
		}

		// Extract images for the slide.
		sldConts[i].Image = make([]image.Image, len(pCont.xmlRels[i].images))
		for j, imagePath := range pCont.xmlRels[i].images {
			sldConts[i].Image[j] = pCont.images[imagePath]
		}
	}

	return sldConts
}

// buildText creates a Text struct from a txBody and its associated slide relationships.
// It concatenates all run texts and determines the link path and type.
func buildText(txBody txBody, xmlRels slideRelationships) *Text {
	var strBuilder strings.Builder
	isSingleLink := true
	var relId string

	if len(txBody.p[0].r) == 0 {
		relId = noHyperlinkId
	} else {
		relId = txBody.p[0].r[0].relId
	}

	for _, p := range txBody.p {
		for _, r := range p.r {
			strBuilder.WriteString(r.text)
			if r.relId == paragraphId {
				continue
			}
			if relId != "" && relId != r.relId {
				isSingleLink = false
			}
			relId = r.relId
		}
	}

	path, linkCat := extractLinkInfo(relId, isSingleLink, xmlRels.relAttr[relId])

	return &Text{
		Value:    strBuilder.String(),
		Path:     path,
		LinkType: linkCat,
	}
}

// extractLinkInfo determines the link path and type for a given relationship ID and its attributes.
func extractLinkInfo(relId string, isSingleLink bool, relAttr relationshipAttr) (string, linkType) {
	path := relAttr.target
	var linkCat linkType

	if isSingleLink {
		if relId == noHyperlinkId {
			linkCat = NoLink
		} else {
			if relAttr.targetMode == "External" {
				if strings.HasPrefix(path, "file:///") {
					path = path[8:]
					linkCat = FileLink
				} else if strings.HasPrefix(path, "mailto:") {
					path = path[7:]
					linkCat = MailLink
				} else {
					linkCat = WebLink
				}
			} else {
				linkCat = SlideLink
			}
		}
	} else {
		linkCat = InvalidLink
	}

	return path, linkCat
}
