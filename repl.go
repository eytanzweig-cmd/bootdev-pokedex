package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, param []string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
		"map": {
			name:        "map",
			description: "Display the next 20 areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area>",
			description: "Display all the pokenmon found in <area>",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon>",
			description: "Try to catch <pokemon>",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon>",
			description: "Inspect the stats of a captured <pokemon>",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)

	wordList := strings.Fields(text)

	return wordList

}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {

		fmt.Print("Pokedex > ")

		scanner.Scan()

		wordList := cleanInput(scanner.Text())

		if len(wordList) > 0 {
			cmd := wordList[0]
			params := make([]string, 0)
			if len(wordList) > 1 {
				params = wordList[1:len(wordList)]
			}

			cmdDetails, ok := cfg.cmdRegistry[cmd]

			if ok {
				err := cmdDetails.callback(cfg, params)
				if err != nil {
					fmt.Println("Error:", err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}

}
