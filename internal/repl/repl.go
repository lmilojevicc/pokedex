package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lmilojevicc/pokedex/internal/commands"
	"github.com/lmilojevicc/pokedex/internal/pokeapi"
	"github.com/lmilojevicc/pokedex/internal/repository"
)

func Run() {
	availableCommands := commands.GetCommands()
	scanner := bufio.NewScanner(os.Stdin)
	configuration := commands.Config{
		UserPokemonRepository: repository.NewInMemoryPokemonRepository(),
		DisplayedFirst:        false,
		Cache:                 *pokeapi.NewCache(30 * time.Second),
	}

	fmt.Println("Welcome to Pokedex! Type 'help' to find out about available commands")
	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		cleaned := cleanInput(input)
		if len(cleaned) <= 0 {
			continue
		}

		cmd := cleaned[0]
		args := cleaned[1:]

		if builtin, ok := availableCommands[cmd]; ok {
			err := builtin.Callback(&configuration, args)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}

		fmt.Printf("Unknown command: %s\n", cleaned[0])
	}
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}
