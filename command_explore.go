package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	area := args[0]

	fmt.Printf("Exploring %s...\n", area)

	locArea, err := cfg.pokeapiClient.LocationArea(area)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, pkm := range locArea.PokemonEncounters {
		name := pkm.Pokemon.Name
		fmt.Printf("- %s\n", name)
	}

	return nil
}
