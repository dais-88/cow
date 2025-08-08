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

// unzip.go
//
// This file provides functions to extract files from a .pptx archive.
// It unzips the .pptx file and retrieves internal XML documents and image files
// for further processing.

package read

import (
	"archive/zip"
	"bytes"
	"cow/errkit"
	"io"
	"path/filepath"
)

// pptxFileMap is a custom type that maps file names to their contents as bytes.Buffer pointers.
// It is used to store XML files, image data, and other resources extracted from a PPTX archive.
type pptxFileMap map[string]*bytes.Buffer

// pptxResources is a struct that organizes the extracted resources from a PPTX archive.
// It groups slide XML files, relationship files, media files (such as images), and layout files
// for convenient access and further processing.
type pptxResources struct {
	slides        pptxFileMap // Slide XML files
	relationships pptxFileMap // Relationship XML files for slides
	media         pptxFileMap // Media files (images, etc.)
	layouts       pptxFileMap // Slide layout XML files
}

// extractPptxFiles unzips the specified PPTX file and reads its contents.
// It extracts slide XML files, relationship files, media files, and layout files,
// and stores them in a pptxResources struct for further processing.
// Returns a pointer to pptxResources and an error if any occurs.
func extractPptxFiles(pptx string) (*pptxResources, error) {

	slidesDir := filepath.ToSlash(`ppt/slides`)
	slidesRelsDir := filepath.ToSlash(`ppt/slides/_rels`)
	mediaDir := filepath.ToSlash(`ppt/media`)
	slideLayoutsDir := filepath.ToSlash(`ppt/slideLayouts`)

	dirFileMap := map[string](pptxFileMap){
		slidesDir:       make(pptxFileMap),
		slidesRelsDir:   make(pptxFileMap),
		mediaDir:        make(pptxFileMap),
		slideLayoutsDir: make(pptxFileMap),
	}

	zipFile, err := zip.OpenReader(pptx)
	if err != nil {
		return nil, errkit.List("read_unzip_01")
	}
	defer zipFile.Close()

	for _, file := range zipFile.File {
		fileBase := filepath.Base(file.Name)
		fileDir := filepath.Dir(file.Name)
		fileDir = filepath.ToSlash(fileDir)

		_, ok := dirFileMap[fileDir]
		if !ok {
			continue
		}

		src, err := file.Open()
		if err != nil {
			return nil, errkit.List("read_unzip_01")
		}
		defer src.Close()

		var buffer bytes.Buffer
		_, err = io.Copy(&buffer, src)
		if err != nil {
			return nil, errkit.List("read_unzip_01")
		}

		dirFileMap[fileDir][fileBase] = &buffer
	}

	resources := pptxResources{
		slides:        dirFileMap[slidesDir],
		relationships: dirFileMap[slidesRelsDir],
		media:         dirFileMap[mediaDir],
		layouts:       dirFileMap[slideLayoutsDir],
	}

	return &resources, nil
}
