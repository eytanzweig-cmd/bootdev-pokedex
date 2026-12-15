package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands() map[string]cliCommand {
		return map[string]cliCommand {
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)

	wordList := strings.Split(text, " ")

	wordList = slices.DeleteFunc(wordList, func(w string) bool { return w == "" })

	return wordList

}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {

		fmt.Print("Pokedex > ")

		scanner.Scan()

		wordList := cleanInput(scanner.Text())

		if len(wordList) > 0 {
			cmd := wordList[0]
			cmdDetails, ok := getCommands()[cmd]
			if ok {
				err := cmdDetails.callback()
				if err != nil {
					fmt.Println("Error:", err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}

}
