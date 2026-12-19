package main

import (
	"fmt"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"
)

func commandMap(cfg *config, param []string) error {
	next, prev, areaList, err := pokeapi.GetLocAreaList(cfg.client, cfg.cache, cfg.landAreaNext)

	if err == nil {
		cfg.landAreaNext = next
		cfg.landAreaPrev = prev

		for i := range areaList {
			fmt.Println(areaList[i])
		}
	}

	return err
}

func commandMapb(cfg *config, param []string) error {
	if cfg.landAreaPrev == "" {
		fmt.Println("You're on the first page")
		return nil
	}
	next, prev, areaList, err := pokeapi.GetLocAreaList(cfg.client, cfg.cache, cfg.landAreaPrev)

	if err == nil {
		cfg.landAreaNext = next
		cfg.landAreaPrev = prev

		for i := range areaList {
			fmt.Println(areaList[i])
		}
	}

	// return statement just to avoid error marking
	return err
}
