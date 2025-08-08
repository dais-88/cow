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

// parse_text.go
//
// This file parses XML files under the `ppt/slides` directory (e.g., slide1.xml, slide2.xml, etc.)
// to extract text content written in text boxes as well as Relationship ID information.
//
// Unlike other directories such as `ppt/slideLayouts` and `ppt/slides/_rels`,
// which are parsed using predefined structs,
// slide XML files are processed using a map-based approach.
//
// This design choice enables precise detection of mixed content elements,
// such as the exact position of <a:br/> tags within slide titles,
// which is necessary when handling line breaks embedded in the middle of text.

package read

import (
	"encoding/xml"
	"fmt"
)

// noHyperlinkId is a constant representing the absence of a hyperlink relationship in slide XML.
const noHyperlinkId = "#noHyperlink"

// paragraphId is a constant representing a paragraph break in slide text.
const paragraphId = "#paragraph"

// run represents a text node in a slide XML file.
// It holds the text content and an optional relationship ID (e.g., for hyperlinks).
type run struct {
	text  string // The actual text content of the run.
	relId string // Relationship ID, such as for hyperlinks.
}

// paragraph represents a paragraph element containing multiple run elements.
type paragraph struct {
	r []run // List of runs (text nodes) in the paragraph.
}

// txBody represents the text body of a slide, which contains multiple paragraphs.
type txBody struct {
	p []paragraph // List of paragraphs in the text body.
}

// textNode is a helper struct used during XML parsing to build up the text structure of a slide.
type textNode struct {
	r              run       // Current run being parsed.
	p              paragraph // Current paragraph being parsed.
	tb             txBody    // Current text body being parsed.
	is1stPrgParsed bool      // Flag to indicate if the first paragraph has been parsed.
}

// slideTextData holds the parsed text body and show attribute for a single slide.
type slideTextData struct {
	txBodyList []txBody // List of text bodies for the slide.
	show       string   // Value of the "show" attribute in the slide XML.
}

// parseSlideTexts parses the text data from files in `ppt/slides/slide[0-9]+.xml`.
// It returns a slice of slideTextData, one for each slide.
func parseSlideTexts(slideFiles pptxFileMap) ([]slideTextData, int, error) {
	sldCount := len(slideFiles)
	sldNXml := make([]slideTextData, sldCount)

	for i := 0; i < sldCount; i++ {
		key := fmt.Sprintf("slide%d.xml", i+1)
		decoder := xml.NewDecoder(slideFiles[key])
		txNode := newTextNode()

		for {
			// Get the next XML token in order.
			tok, err := decoder.Token()
			if err != nil {
				break
			}
			// Parse the token and update the slide text data.
			err = txNode.parseToken(tok, decoder, &sldNXml[i])
			if err != nil {
				return nil, 0, err
			}
		}
	}
	return sldNXml, sldCount, nil
}

// newParagraph creates and returns a new paragraph with an empty run slice.
func newParagraph() *paragraph {
	var p paragraph
	p.r = make([]run, 0, 2)
	return &p
}

// newRun creates and returns a new run with default values.
func newRun(text string, relId string) *run {
	r := run{
		text:  text,
		relId: relId,
	}
	return &r
}

// newTxBody creates and returns a new txBody with an empty paragraph slice.
func newTxBody() *txBody {
	var tb txBody
	tb.p = make([]paragraph, 0, 2)
	return &tb
}

// newTextNode creates and returns a new textNode for XML parsing.
func newTextNode() *textNode {
	return &textNode{
		r:              *newRun("", noHyperlinkId),
		p:              *newParagraph(),
		tb:             *newTxBody(),
		is1stPrgParsed: false,
	}
}

// parseToken processes an XML token and updates the textNode and slideTextData accordingly during parsing.
func (tn *textNode) parseToken(tok xml.Token, decoder *xml.Decoder, sldNXml *slideTextData) error {
	switch elem := tok.(type) {

	case xml.StartElement:
		switch elem.Name.Local {
		case "sld":
			attr := elem.Attr
			for _, a := range attr {
				if a.Name.Local == "show" {
					sldNXml.show = a.Value
				}
			}
		case "t":
			var t string
			if err := decoder.DecodeElement(&t, &elem); err != nil {
				return err
			}
			tn.r.text = t
		case "br":
			tn.r.text = "\n"
		case "p":
			if tn.is1stPrgParsed {
				tn.p.r = append(tn.p.r, *newRun("\n", paragraphId))
			}
			tn.is1stPrgParsed = true
		case "hlinkClick":
			attr := elem.Attr
			for _, a := range attr {
				if a.Name.Local == "id" {
					tn.r.relId = a.Value
					break
				}
			}
		}

	case xml.EndElement:
		switch elem.Name.Local {
		case "r":
			tn.p.r = append(tn.p.r, tn.r)
			tn.r = *newRun("", noHyperlinkId)
		case "br":
			tn.p.r = append(tn.p.r, tn.r)
			tn.r = *newRun("", noHyperlinkId)
		case "p":
			tn.tb.p = append(tn.tb.p, tn.p)
			tn.p = *newParagraph()
		case "txBody":
			sldNXml.txBodyList = append(sldNXml.txBodyList, tn.tb)
			tn.tb = *newTxBody()
			tn.is1stPrgParsed = false
		}
	}

	return nil
}
