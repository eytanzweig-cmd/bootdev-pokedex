package main

import (
	"fmt"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"
)

func commandMap(cfg *config) error {
	next, prev, areaList := pokeapi.GetLocAreaData(cfg.client, cfg.cache, cfg.landAreaNext)

	cfg.landAreaNext = next
	cfg.landAreaPrev = prev

	for i := range areaList {
		fmt.Println(areaList[i])
	}

	// return statement just to avoid error marking
	return nil
}

func commandMapb(cfg *config) error {
	if cfg.landAreaPrev == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	next, prev, areaList := pokeapi.GetLocAreaData(cfg.client, cfg.cache, cfg.landAreaPrev)

	cfg.landAreaNext = next
	cfg.landAreaPrev = prev

	for i := range areaList {
		fmt.Println(areaList[i])
	}

	// return statement just to avoid error marking
	return nil
}
