package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(args) > 0 {
		return fmt.Errorf("no arguments needed")
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
