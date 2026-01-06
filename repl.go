package main

import "strings"

func cleanInput(text string) []string {
	// make the whole string lowercase:
	textEdit := strings.ToLower(text)
	// trim leading and trailing spaces:
	textEdit = strings.TrimSpace(textEdit)
	// split string into a slice:
	textEditSlice := strings.Split(textEdit, " ")

	var cleanedInput []string
	for i := range textEditSlice {
		if textEditSlice[i] == " " || len(textEditSlice[i]) == 0 {
			continue
		}
		cleanedInput = append(cleanedInput, textEditSlice[i])
	}

	return cleanedInput
}


