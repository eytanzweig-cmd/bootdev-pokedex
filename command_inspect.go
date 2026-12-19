package main

import (
	"fmt"
)

func commandInspect(cfg *config, param []string) error {
	pokeDex := *cfg.pokeDex

	if len(param) == 0 {
		return fmt.Errorf("No pokemon to inspect provided")
	}

	entry, found := pokeDex[param[0]]

	if !found {
		fmt.Printf("You must have caught a %s to inspect it!\n", param[0])
		return nil
	}

	fmt.Printf("Name: %s\n", entry.Name)
	fmt.Printf("Height: %v\n", entry.Height)
	fmt.Printf("Weight: %v\n", entry.Weight)
	fmt.Println("Stats:")
	for i := range entry.Stats {
		fmt.Printf("  -%s: %v\n", entry.Stats[i].Stat.Name, entry.Stats[i].BaseStat)
	}
	fmt.Println("Types:")
	for i := range entry.Types {
		fmt.Printf("  -%s\n", entry.Types[i].Type.Name)
	}
	return nil
}
