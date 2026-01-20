# ASCII Art Generator

A Go-based command-line tool that converts text into ASCII art using a standard font template.

## Description

This program takes a string as input and converts it into decorative ASCII art. Each character is rendered using 8 lines of ASCII characters, creating a visually appealing text-based output.

## Features

- Converts text to ASCII art using standard font
- Supports special characters like `\n` for newlines and `\t` for tabs
- Handles empty lines and multiple line breaks
- Validates input to ensure only ASCII table characters are used
- Clean error handling for invalid inputs

## Project Structure

```
ascii-art/
├── main.go              # Main entry point
├── go.mod               # Go module definition
├── standard.txt         # Font template file
├── funcs/               # Package containing utility functions
│   ├── Conversion.go    # Converts strings to character codes
│   ├── loadStandardFont.go  # Loads the font template
│   └── Printing.go      # Generates ASCII art output
└── README.md
```

## Requirements

- Go 1.22.0 or higher
- `standard.txt` font file in the project root

## Installation

1. Clone or download this repository:
   ```bash
   git clone https://github.com/roshail3/ascii-art-go.git
   cd ascii-art-go
   ```

2. Build the project:
   ```bash
   go build
   ```

## Usage

Run the program with a single text argument:

```bash
./ascii-art "Your Text Here"
```

### Examples

**Basic text:**
```bash
./ascii-art "Hello"
```
Output:
```
 _    _          _   _
| |  | |        | | | |
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/
```

**With newlines:**
```bash
./ascii-art "Hello\nWorld"
```

**With tabs:**
```bash
./ascii-art "Hello\tWorld"
```

## How It Works

1. **Input Processing**: The program accepts a single command-line argument and processes escape sequences (`\n` for newlines, `\t` for tabs)

2. **Font Loading**: Loads the ASCII art character templates from `standard.txt`

3. **Character Conversion**: Converts each character in the input string to its corresponding ASCII code

4. **ASCII Art Generation**: For each character, retrieves the 8-line ASCII art representation from the font file and combines them to create the output

5. **Output**: Prints the resulting ASCII art to the console

## Functions

### funcs.LoadStandardFont()
Reads the `standard.txt` file and returns all lines as a slice of strings.

### funcs.Conversion(input string) []int
Converts a string into a slice of integer character codes. Handles special escape sequences like `\n`.

### funcs.Printing(input []int, str []string) [][]string
Generates the ASCII art representation by mapping character codes to their 8-line representations from the font template.

## Error Handling

- **No arguments**: Displays an error message if no text is provided
- **Multiple arguments**: Requires exactly one argument
- **Invalid characters**: Returns an error message for non-ASCII characters

## License

This project is provided as-is for educational purposes.

## Contributing

Feel free to submit issues or pull requests to improve this project.
