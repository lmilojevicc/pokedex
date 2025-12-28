package pokeapi

const BASE_LOCATION_AREA_URL = "https://pokeapi.co/api/v2/location-area"

type LocationArea struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}
