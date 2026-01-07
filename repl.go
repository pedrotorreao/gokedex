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

		text_input := cleanInput(scanner.Text())
		if len(text_input) == 0 {
			fmt.Println("Invalid input. Please, enter some text.")
			continue
		}

		commandIn := text_input[0]

		if cmd, exists := getCommandRegistry()[commandIn]; exists {
			err := cmd.callback()
			if err != nil {
				fmt.Printf("Error executing command '%s': %v\n", commandIn, err)
			}
			continue
		} else {
			fmt.Printf("Unknown command: %s. Type 'help' to see available commands.\n", commandIn)
		}
	}
}
