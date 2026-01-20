// LoadStandardFont function reads lines from a file named "standard.txt" and
// returns them as a slice of strings. Each string in the slice represents a line
// from the file.

// Algorithm:
//   1. Open the "standard.txt" file for reading.
//   2. Create a scanner to read lines from the file.
//   3. Iterate over each line in the file using the scanner.
//   4. Append each line to a slice of strings.
//   5. If there is an error during scanning, log the error and exit with a fatal
//      error.
//   6. Close the file.
//   7. Return the slice of strings containing the lines read from the file.


package funcs

import (
	"bufio"
	"log"
	"os"
)

func LoadStandardFont() []string {
	file, err := os.Open("standard.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var fileLines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fileLines = append(fileLines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return fileLines
}
