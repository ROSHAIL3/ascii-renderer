package funcs

// Conversion function converts a given string into a slice of integers representing
// the Unicode code points of each character in the string. Additionally, it treats
// the "\n" sequence as a special case and replaces it with the ASCII code for the
// "DEL" (delete) character (127).

// Algorithm:
//   1. Initialize an empty slice of integers to store the Unicode code points.
//   2. Iterate over each character in the input string.
//   3. Convert each character into its Unicode code point representation.
//   4. Check if the current character is the escape sequence "\n".
//   5. If "\n" is found, replace it with the ASCII code for the "DEL" character (127).
//   6. Append the Unicode code point to the slice.
//   7. Return the slice containing the Unicode code points of the input string.
func Conversion(input string) []int {
	word := make([]int, 0, len(input))
	for i := 0; i < len(input); i++ {
		char := int(rune(input[i]))
		if input[i] == '\\' && i < len(input)-1 && input[i+1] == 'n' {
			char = 127
			i++
		}
		word = append(word, char)
	}
	return word
}
