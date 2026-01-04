package pokeapi

const (
	BaseURL          = "https://pokeapi.co/api/v2"
	LocationAreaPath = "/location-area"
	PokemonPath      = "/pokemon"
)

type LocationAreaRes struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaNameRes struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// Pokemon Resopnse
type NamedAPIResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonAbility struct {
	Ability  NamedAPIResource `json:"ability"`
	IsHidden bool             `json:"is_hidden"`
	Slot     int              `json:"slot"`
}

type PokemonCries struct {
	Latest string `json:"latest"`
	Legacy string `json:"legacy"`
}

type PokemonMoveVersion struct {
	LevelLearnedAt  int              `json:"level_learned_at"`
	MoveLearnMethod NamedAPIResource `json:"move_learn_method"`
	Order           any              `json:"order"`
	VersionGroup    NamedAPIResource `json:"version_group"`
}

type PokemonMove struct {
	Move                NamedAPIResource     `json:"move"`
	VersionGroupDetails []PokemonMoveVersion `json:"version_group_details"`
}

type PokemonPastAbilityDetail struct {
	Ability  any  `json:"ability"`
	IsHidden bool `json:"is_hidden"`
	Slot     int  `json:"slot"`
}

type PokemonPastAbility struct {
	Abilities  []PokemonPastAbilityDetail `json:"abilities"`
	Generation NamedAPIResource           `json:"generation"`
}

type PokemonStat struct {
	BaseStat int              `json:"base_stat"`
	Effort   int              `json:"effort"`
	Stat     NamedAPIResource `json:"stat"`
}

type PokemonType struct {
	Slot int              `json:"slot"`
	Type NamedAPIResource `json:"type"`
}

type PokemonRes struct {
	Abilities              []PokemonAbility     `json:"abilities"`
	BaseExperience         int                  `json:"base_experience"`
	Cries                  PokemonCries         `json:"cries"`
	Forms                  []NamedAPIResource   `json:"forms"`
	Height                 int                  `json:"height"`
	HeldItems              []any                `json:"held_items"`
	ID                     int                  `json:"id"`
	IsDefault              bool                 `json:"is_default"`
	LocationAreaEncounters string               `json:"location_area_encounters"`
	Moves                  []PokemonMove        `json:"moves"`
	Name                   string               `json:"name"`
	Order                  int                  `json:"order"`
	PastAbilities          []PokemonPastAbility `json:"past_abilities"`
	PastTypes              []any                `json:"past_types"`
	Species                NamedAPIResource     `json:"species"`
	Stats                  []PokemonStat        `json:"stats"`
	Types                  []PokemonType        `json:"types"`
	Weight                 int                  `json:"weight"`
}
