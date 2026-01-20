// Printing function generates a 2D slice representing the lines of characters
// to be printed based on the input slice of integer character codes and a slice
// of strings representing the characters.

// Algorithm:
//   1. Initialize a 2D slice 'word' with 8 inner slices to represent 8 lines of characters.
//   2. Iterate over each character code in the 'input' slice.
//   3. Calculate the index of the character in the 'str' slice by subtracting 32
//      (ASCII value of space) from the character code.
//   4. If the character code corresponds to the newline character (ASCII 95), add
//      a newline character to the last line of the 'word' slice.
//   5. If the character code is out of range, return a 2D slice containing a single
//      error message.
//   6. For each line (from 0 to 7), append the corresponding part of the character
//      from the 'str' slice to the respective line in the 'word' slice.
//   7. Return the 'word' slice containing the lines of characters to be printed.


package funcs

func Printing(input []int, str []string) [][]string {
	word := [][]string{{}, {}, {}, {}, {}, {}, {}, {}}
	for _, charCode := range input {
		charIndex := charCode - 32
		if charIndex == 95 {
			word[7] = append(word[7], "\n")
		} else if charIndex < 0 || charIndex >= 96 {
			return [][]string{{"\nCAN'T YOU JUST USE ASCII TABLE CHARACTERS !! \n"}}
		}
		for j := range word {
			if charIndex == 95 {
				word[7] = append(word[7], "\n")
				break
			}
			word[j] = append(word[j], str[charIndex*9+j+1])
		}
	}
	return word
}
