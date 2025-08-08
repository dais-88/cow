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

// image.go
//
// This file handles decoding of image files located in the ppt/media folder after unzipping a .pptx archive.

package read

import (
	"cow/errkit"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// decodePptxImages decodes image files from the ppt/media folder and returns them as a map.
func decodePptxImages(mediaFiles pptxFileMap) (map[string]image.Image, error) {
	decodedImages := map[string]image.Image{}

	for key, value := range mediaFiles {
		img, _, err := image.Decode(value)
		if err != nil {
			return nil, errkit.List("read_01")
		}
		decodedImages[key] = img
	}

	return decodedImages, nil
}
