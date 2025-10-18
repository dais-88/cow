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

package main

import (
	"bufio"
	"cow/action"
	"cow/analysis"
	_ "cow/errkit"
	"cow/param"
	"cow/read"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

const verion = "v0.1.1"

// init performs initial setup before the main function executes.
// It configures the log output format, checks the command-line arguments,
// and verifies that the specified PPTX file exists.
// If any check fails, the program terminates with an appropriate error message.
func init() {
	// version information
	if len(os.Args) == 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Printf("cow %s\n", verion)
		os.Exit(0)
	}

	// Check if the correct number of arguments is provided.
	if len(os.Args) != 2 {
		binaryName := filepath.Base(os.Args[0])

		switch runtime.GOOS {
		case "windows":
			log.Fatalf("Usage: .\\%s <path_to_pptx_file>", binaryName)
		case "darwin":
			log.Fatalf("Usage: ./%s <path_to_pptx_file>", binaryName)
		}
	}

	// Check if the provided file exists and is a valid PPTX file.
	if _, err := os.Stat(os.Args[1]); os.IsNotExist(err) {
		log.Fatalf("File does not exist: %s", os.Args[1])
	}
}

// The entry point of the application.
func main() {
	excecute()
	waitForExit()
}

// excecute runs the main workflow of the application.
// It initializes error messages, reads and parses the PPTX file,
// generates parameters, analyzes slide transitions, and executes slide tasks.
// If any error occurs during the process, it is logged and the function returns.
func excecute() {

	sldConts, sldCount, err := read.Read(os.Args[1])
	if err != nil {
		log.Printf("\n%v", err)
		return
	}

	routes, rests, tasks, err := param.Param(sldConts, sldCount)
	if err != nil {
		log.Printf("\n%v", err)
		return
	}

	adjList, err := analysis.Analysis(routes, sldCount)
	if err != nil {
		log.Printf("\n%v", err)
		return
	}

	err = action.Action(rests, tasks, adjList)
	if err != nil {
		log.Printf("\n%v", err)
		return
	}
}

// waitForExit waits for the user to press Enter or Return before exiting the application.
func waitForExit() {
	switch runtime.GOOS {
	case "windows":
		fallthrough
	case "linux":
		fmt.Print("Press Enter to exit...")
	case "darwin":
		fmt.Print("Press Return to exit...")
	}

	bufio.NewReader(os.Stdin).ReadBytes('\n')
}
