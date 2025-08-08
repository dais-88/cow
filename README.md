# Cow

**Your friendly co-worker Cow.**  
Cow is an open-source Robotic Process Automation (RPA) tool.  
It offers only simple features and is designed to be easy to use, especially for beginners in programming.

## Features

Cow does not have a GUI.  
Users write a series of tasks in a `.pptx` file using a specific layout.  
These slides act as **instructions for co-workers**.  
Cow reads the `.pptx` file and automatically executes the process.  
Unlike traditional code, `.pptx` files are also easy for humans to read.

Cow runs on Windows and macOS.  
Other operating systems (especially Linux) are currently not supported.

## Installation

An application binary is not currently provided, so please build the project yourself.  
This project uses [robotgo](https://github.com/go-vgo/robotgo), so be sure to follow its installation instructions as well.

## Project Structure

The project is organized into several packages:

- **main**  
  The entry point of the RPA application.

- **read/**  
  Responsible for reading `.pptx` files. This package unzips and parses XML files, and decodes embedded images.

- **param/**  
  Validates task parameters. Also includes utility functions used by action tasks.

- **analysis/**  
  Performs static analysis on the task flow.

- **action/**  
  Executes the automation process based on the parsed instructions.

- **tasktype/**  
  Defines the types of tasks supported by the application.

- **errkit/**  
  A utility package for error handling.

## Creating the `.pptx` Instruction File
When creating `.pptx` files for automation, please follow these guidelines carefully to ensure correct behavior.

The provided "sample.pptx" file includes a slide master named "Instruction".
When writing automation tasks, always use this slide master to ensure the correct layout and object structure.

Cow reads `.pptx` files by unzipping them, parsing the underlying XML data, and extracting text content according to the object hierarchy in the Selection Pane.
This hierarchy directly affects the reading order of task parameters.

### [Important] Important Notes on the Selection Pane

- **Do not change the hierarchy of text boxes** in the Selection Pane.
- If you delete a text box and create a new one, the new object will appear **at the top of the hierarchy**, even if its layout looks identical.  
  *This behavior has been confirmed in Microsoft PowerPoint; it may differ in other presentation software.*
- This can cause the application to **read parameters in the wrong order**, leading to unexpected behavior or failures.

To avoid issues:
- Use the provided slide design without modifying the structure.
- Avoid deleting and recreating text boxes.
- Do not change the Z-order (front/back) or object order in the Selection Pane.

Maintaining the original hierarchy ensures the application reads parameters correctly and performs tasks as intended.

## Disclaimer

This software was developed independently as a personal project.  
The author created this application entirely in private hours using personal resources.  
It does not use any proprietary code, data, or confidential information from any current or former employer.  

The authors and contributors shall not be held liable for any damages arising from the use of this software.  
Use it entirely at your own risk.

## License

This project is licensed under the Apache License 2.0. See the [LICENSE](LICENSE) file for details.  
This project uses [robotgo](https://github.com/go-vgo/robotgo), which is also licensed under the Apache License 2.0.
