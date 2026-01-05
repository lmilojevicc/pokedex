package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"github.com/lmilojevicc/pokedex/internal/models"
	"github.com/lmilojevicc/pokedex/internal/pokeapi"
)

func commandPokedex(conf *Config, args []string) error {
	pokemons, _ := conf.UserPokemonRepository.GetAllPokemons()
	if len(pokemons) <= 0 {
		return fmt.Errorf("you don't have any pokemons")
	}

	fmt.Println("Your Pokedex:")
	for _, pokemon := range pokemons {
		fmt.Printf("- %s\n", pokemon.Name)
	}

	return nil
}

func printPokemonInfo(pokemon models.Pokemon) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Base Experience: %d\n", pokemon.BaseExperience)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("- Type: %s\n", t.Name)
		fmt.Printf("  More information on %s type at: %s\n", t.Name, t.URL)
	}
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("- %s: %d\n", s.Stat.Name, s.BaseStat)
		fmt.Printf("  More information on %s stat at: %s\n", s.Stat.Name, s.Stat.URL)
	}
}

func commandInspect(conf *Config, args []string) error {
	for _, arg := range args {
		pokemon, err := conf.UserPokemonRepository.GetPokemon(arg)
		if err != nil {
			return fmt.Errorf("you have not caught %s", arg)
		}
		printPokemonInfo(pokemon)
	}
	return nil
}

func isCaught(baseExp int) bool {
	const scalingFactor = 60.0

	if baseExp <= 0 {
		return true
	}

	chance := scalingFactor / float64(baseExp)

	if chance > 1.0 {
		chance = 1.0
	}

	return rand.Float64() < chance
}

func commandCatch(conf *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("must provide at least one pokemon name when trying to catch pokemon")
	}

	for _, arg := range args {
		url := pokeapi.BaseURL + pokeapi.PokemonPath + "/" + arg
		entry, ok := conf.Cache.Get(url)
		var pokemonResponse pokeapi.PokemonRes
		if ok {
			if err := json.Unmarshal(entry.Val, &pokemonResponse); err != nil {
				return fmt.Errorf("error unmarshalling cache: %w", err)
			}
		} else {
			res, err := http.Get(url)
			if err != nil {
				return fmt.Errorf("error fetching resource: %w", err)
			}

			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("API returned status %d for %s", res.StatusCode, url)
			}

			if err = json.NewDecoder(res.Body).Decode(&pokemonResponse); err != nil {
				return fmt.Errorf("error decoding request body: %w", err)
			}
		}

		fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResponse.Name)

		caught := isCaught(pokemonResponse.BaseExperience)
		if !caught {
			return fmt.Errorf("%s escaped", pokemonResponse.Name)
		}

		pokemon := models.FromResponseToPokemon(pokemonResponse)
		err := conf.UserPokemonRepository.AddPokemon(pokemon)
		if err != nil {
			return fmt.Errorf("error adding %s to pokedex: %v", pokemon.Name, err)
		}
		fmt.Printf("Caught %s!\n", pokemonResponse.Name)
	}

	return nil
}

func processMap(url string, conf *Config) error {
	entry, ok := conf.Cache.Get(url)
	var body []byte
	if ok {
		body = entry.Val
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("error fetching resource: %w", err)
		}

		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("API returned status %d for %s", res.StatusCode, url)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("error processing request body: %w", err)
		}

		conf.Cache.Add(url, body)
	}

	var locationArea pokeapi.LocationAreaRes
	if err := json.Unmarshal(body, &locationArea); err != nil {
		return fmt.Errorf("error unmarshalling location area data: %w", err)
	}

	conf.Next = locationArea.Next
	conf.Previous = locationArea.Previous

	for _, loc := range locationArea.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMap(conf *Config, args []string) error {
	url := pokeapi.BaseURL + pokeapi.LocationAreaPath
	conf.DisplayedFirst = true

	if conf.Next != nil {
		url = *conf.Next
	}

	return processMap(url, conf)
}

func commandMapB(conf *Config, args []string) error {
	url := pokeapi.BaseURL + pokeapi.LocationAreaPath

	if conf.Previous != nil {
		url = *conf.Previous
	} else if conf.DisplayedFirst {
		conf.DisplayedFirst = false
	} else {
		fmt.Println("you are on the first page")
		return nil
	}

	err := processMap(url, conf)
	if err != nil {
		return err
	}

	return nil
}

func commandExplore(conf *Config, args []string) error {
	if len(args) <= 0 {
		return fmt.Errorf("'explore' must be called with at least 1 arg")
	}

	for _, arg := range args {
		fmt.Printf("Exploring %s...\n", arg)

		url := pokeapi.BaseURL + pokeapi.LocationAreaPath + "/" + arg

		entry, ok := conf.Cache.Get(url)
		var body []byte
		if ok {
			body = entry.Val
		} else {
			res, err := http.Get(url)
			if err != nil {
				return fmt.Errorf("error fetching resource: %s", err)
			}

			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("API returned status %d for %s", res.StatusCode, url)
			}

			body, err = io.ReadAll(res.Body)
			if err != nil {
				return fmt.Errorf("error processing request body: %s", err)
			}

			conf.Cache.Add(url, body)
		}

		var encounters pokeapi.LocationAreaNameRes
		if err := json.Unmarshal(body, &encounters); err != nil {
			return fmt.Errorf("error unmarshalling: %s", err)
		}

		if len(encounters.PokemonEncounters) <= 0 {
			fmt.Printf("No Pokemons found in %s\n", arg)
		} else {
			fmt.Println("Found Pokemons:")
			for _, encounter := range encounters.PokemonEncounters {
				fmt.Printf("- %s\n", encounter.Pokemon.Name)
			}
		}
	}
	return nil
}
