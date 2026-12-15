package main

import (
	"fmt"
	"slices"
	"strings"
	"os"
	"bufio"
)

func cleanInput(text string) []string {
	text = strings.ToLower(text)

	wordList := strings.Split(text, " ")

	wordList = slices.DeleteFunc(wordList, func(w string) bool {return w == ""})

	return wordList

}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for 	{

		fmt.Print("Pokedex > ")

		scanner.Scan()

		wordList := cleanInput(scanner.Text())

		if len(wordList) > 0 {
			fmt.Println("Your command was:", wordList[0])
		}
	}

}
