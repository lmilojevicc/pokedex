package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/lmilojevicc/pokedex/internal/pokeapi"
)

func processMap(url string, conf *Config) error {
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error fetching resource: %s", err)
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error processing request body: %s", err)
	}

	var locationArea pokeapi.LocationArea
	if err := json.Unmarshal(body, &locationArea); err != nil {
		return fmt.Errorf("error unmarshalling: %s", err)
	}

	conf.Next = locationArea.Next
	conf.Previous = locationArea.Previous

	for _, loc := range locationArea.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMap(conf *Config) error {
	url := pokeapi.BASE_LOCATION_AREA_URL
	conf.DisplayedFirst = true

	if conf.Next != nil {
		url = *conf.Next
	}

	err := processMap(url, conf)
	if err != nil {
		return err
	}

	return nil
}

func commandMapB(conf *Config) error {
	url := pokeapi.BASE_LOCATION_AREA_URL

	fmt.Printf("%v\n", conf)
	if conf.Previous != nil {
		url = *conf.Previous
	} else if conf.Previous == nil && conf.DisplayedFirst {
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
