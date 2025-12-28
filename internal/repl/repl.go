package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lmilojevicc/pokedex/internal/commands"
	"github.com/lmilojevicc/pokedex/internal/pokeapi"
)

func Run() {
	availableComamnds := commands.GetCommands()
	scanner := bufio.NewScanner(os.Stdin)
	configuration := commands.Config{
		DisplayedFirst: false,
		Cache:          *pokeapi.NewCache(30 * time.Second),
	}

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

		if builtin, ok := availableComamnds[cmd]; ok {
			builtin.Callback(&configuration)
			continue
		}

		fmt.Printf("Unknown command: %s\n", cleaned[0])
	}
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}
