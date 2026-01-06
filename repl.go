package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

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

func replInit() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}

		text := scanner.Text()
		text_slice := cleanInput(text)
		if len(text_slice) == 0 {
			fmt.Println("Invalid input. Please, enter some text.")
			continue
		}
		fmt.Printf("Your command was: %s\n", text_slice[0])
	}
}
