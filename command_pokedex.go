package main

import (
	"fmt"
)

func commandPokedex(cfg *config, param []string) error {
	pokeDex := *cfg.pokeDex

	if len(pokeDex) == 0 {
		fmt.Println("Your pokedex is empty!")
		return nil
	}
	fmt.Println("Your pokedex:")
	for i := range pokeDex {
		fmt.Printf(" - %s\n", pokeDex[i].Name)
	}

	return nil
}
