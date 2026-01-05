package commands

import (
	"github.com/lmilojevicc/pokedex/internal/pokeapi"
	"github.com/lmilojevicc/pokedex/internal/repository"
)

type Config struct {
	Next                  *string
	Previous              *string
	DisplayedFirst        bool
	Cache                 pokeapi.Cache
	UserPokemonRepository repository.PokemonReopsitory
}

type cliCommand struct {
	Name        string
	Description string
	Callback    func(*Config, []string) error
}

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of next 20 location areas in the Pokemon world",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the names of previous 20 location areas in the Pokemon world",
			Callback:    commandMapB,
		},
		"explore": {
			Name:        "explore",
			Description: "Explores the provided areas looking for Pokemons",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "Attempts to catch provided Pokemon",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspects given Pokemon from your pokedex",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "Displays all Pokemons that use caught",
			Callback:    commandPokedex,
		},
	}
}
