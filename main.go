package main

import (
	"fmt"
	"os"
	"strings"
	"ascii-art/funcs"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error: Please provide exactly one argument. ")
		os.Exit(0)
	}

	input := strings.ReplaceAll(os.Args[1], "\\t", "   ")
	input = strings.ReplaceAll(input, "\\n", " \n ")

	fileLines := funcs.LoadStandardFont()
	  isEmpty := true
	  inputarray := strings.Split(input, " \n ")
	  for _, v := range inputarray {
		if v != ""{
			isEmpty = false
		}
	  }
	  if isEmpty {
		inputarray = inputarray[:len(inputarray)-1]
	  }


	for _, word := range inputarray {
		if word != "" {
			fileload := funcs.Conversion(word)
			fileload1 := funcs.Printing(fileload, fileLines)
			for _, line := range fileload1 {
				if strings.Join(line, "") != "" {
					fmt.Println(strings.Join(line, ""))
				}
			}
		} else {
			fmt.Println()
		}
	}
}
