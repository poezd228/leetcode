package main

import "fmt"

func convert(s string, numRows int) string {

	zigzag := numRows - 2
	result := make([][]rune, 0)
	word := []rune(s)

	for len(word) > 0 {
		reel := make([]rune, numRows)
		wordlen := len(word)
		for i := 0; i < min(numRows, wordlen); i++ {
			if len(word) == 0 {
				break
			}
			reel[i] = rune(word[0])

			word = word[1:]

		}
		result = append(result, reel)

		for i := 0; i < zigzag; i++ {
			reel = make([]rune, numRows)
			if len(word) == 0 {
				break
			}
			reel[i+1] = word[0]
			for i, j := 0, len(reel)-1; i < j; i, j = i+1, j-1 {
				reel[i], reel[j] = reel[j], reel[i]
			}
			result = append(result, reel)
			word = word[1:]
		}

	}
	res := ""
	for row := range numRows {
		for _, reel := range result {
			if reel[row] != 0 {
				res += string(reel[row])
			}

		}
	}

	return res
}

func main() {
	s := "PAYPALISHIRING"
	numRows := 4
	fmt.Println(convert(s, numRows))
	fmt.Println("")
}
