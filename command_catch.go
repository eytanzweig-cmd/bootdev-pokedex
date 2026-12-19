package main

import (
	"fmt"
	"math/rand"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"
)

func commandCatch(cfg *config, param []string) error {
	pokeDex := *cfg.pokeDex

	if len(param) == 0 {
		return fmt.Errorf("No pokemon to catch provided")
	}

	_, found := pokeDex[param[0]]

	if found {
		fmt.Printf("You already have a %s!\n", param[0])
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", param[0])

	URL := "https://pokeapi.co/api/v2/pokemon/" + param[0] + "/"
	pokemon, err := pokeapi.GetPokemonDetails(cfg.client, cfg.cache, URL)

	if err != nil {
		return err
	}

	catchChance := 1 / (float64(pokemon.BaseExperience) / 20)

	if rand.Float64() <= catchChance {
		fmt.Printf("%s was caught!\n", param[0])
		pokeDex[param[0]] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", param[0])
	}

	return nil
}
