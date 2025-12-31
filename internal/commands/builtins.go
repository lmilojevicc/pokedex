package commands

import (
	"fmt"
	"os"
)

func commandExit(conf *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(conf *Config, args []string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, c := range GetCommands() {
		fmt.Printf("%s: %s\n", c.Name, c.Description)
	}
	fmt.Println()

	return nil
}
