# Overview

Cow automatically executes a series of tasks according to a program described in a `.pptx` file.  
This document explains the proper way to program automated tasks using a `.pptx` file.

# Editing .pptx Files

Microsoft PowerPoint is generally recommended, but any tool that can edit `.pptx` files—such as Google Slides or Keynote on Mac—should work.  
However, please note that the developer has not verified operation with all editing tools.

# About Layouts

Programs to be executed by Cow should be written using the "Instruction" slide master, which is defined in `sample.pptx`.  
Unless you are developing the Cow system itself, do not add or remove layouts or objects such as text boxes in the Instruction slide master.  
Each layout requires a specific number of text boxes and images, and you must match these numbers exactly.

# Creating a Program

Insert slides according to the sequence of tasks you want to automate.  
For example, use the Mouse layout for mouse operations, and the Keyboard or Write layout for keyboard input.  
![layout of Instruction](./images/layout_of_Instruction.png "layout of Instruction")
1. **Non-related slide**
   - `Note` is Any additional comments or questions. 
   it can be used to insert any text or images for memos or instructions in your workflow.
   - Hidden slides are equivalent to comments in general programming languages.
2. **At least three slides are required**:  
   - `Start` (first slide)  
   - `End` (last slide)  
   - One or more task slides in between except for `Note` or hidden slides

# Entering Parameters

Enter appropriate data in the text boxes of each layout.
Except for the `Start` and `End` layouts, every slide must have **Title**, **Pause**, and **Next** fields.
For branching or looping processes, you must also enter **Branch**.
Other input fields are required for each task's specific processing.
![sample slide](./images/sample_slide.gif "sample slide")
- **Title** is the task name for the slide.
- **Pause** is the pause time (in seconds) after processing.
- **Next/Branch** specify the Title of the next task to execute after processing.
## Important Notes on the Selection Pane

- **Do not change the hierarchy of text boxes** in the Selection Pane.  
![selection](./images/selection.png "selection")
- If you delete a text box and create a new one, the new object will appear **at the top of the hierarchy**, even if its layout looks identical.  
  *This behavior has been confirmed in Microsoft PowerPoint; it may differ in other presentation software.*
- This can cause the application to **read parameters in the wrong order**, leading to unexpected behavior or failures.

To avoid issues:
- Use the provided slide design without modifying the structure.
- Avoid deleting and recreating text boxes.
- Do not change the Z-order (front/back) or object order in the Selection Pane.

Maintaining the original hierarchy ensures the application reads parameters correctly and performs tasks as intended.

# Control Flow

The program is constructed by connecting **Title**, **Next**, and **Branch**.  
- Title serves as the identifier for each slide, so avoid duplicate Titles across slides.
- As an analogy, Title is like a station name, and Next/Branch are like railway tracks.
- For Next or Branch on a slide, you should generally reference a slide that comes after the current one.

![task flow](./images/task_flow.gif "task flow")
- It is possible to reference slides that are not immediately next, and only for loops can you reference one or more previous slides.

# How to Run

You can run Cow from the terminal using the following command format:
```
<path_to_cow_binary> <path_to_pptx_file>
```

For example, if the Cow binary and the `.pptx` file are located in the same folder and your terminal’s current directory is that folder:

- **Windows**
```
.\cow sample.pptx
```
- **macOS / Linux**
```
./cow sample.pptx
```

On **Windows**, you can also run Cow by simply dragging and dropping a `.pptx` file onto the Cow executable.

> **macOS users:**  
> Before running Cow for the first time, make sure the binary has the proper execution permission and remove the quarantine attribute (if any):
> ```
> chmod +x ./cow
> xattr -d com.apple.quarantine ./cow
> ```
> These commands ensure that macOS allows the binary to run.
>
> Also, you must grant Cow permissions in **System Settings > Privacy & Security**:  
> - **Accessibility**  
> - **Screen Recording and System Audio Recording**
>
> Without these permissions, Cow cannot control the mouse and keyboard properly.

# Error Messages

If the information in layouts or text boxes is not appropriate, an error message will be displayed in the terminal.  
![error message](./images/error_message.png "sample error message")  
The slide number and reason for the error will be shown, so please check them.

# Immediate Stop

You can stop the automation safely at any time by moving your mouse.
This provides an immediate stop function in case the process behaves unexpectedly.

# Feedback

These rules may evolve as the project develops.  
Please share your feedback and ideas on GitHub Discussions or on Reddit!