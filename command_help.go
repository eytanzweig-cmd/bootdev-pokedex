package main

import (
	"fmt"
)

func commandHelp(cfg *config, param []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range cfg.cmdRegistry {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	// return statement just to avoid error marking
	return nil
}
