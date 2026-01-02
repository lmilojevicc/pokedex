package models

import (
	"github.com/lmilojevicc/pokedex/internal/pokeapi"
)

type SlotItem struct {
	Name string
	URL  string
}

type PokemonType SlotItem

type PokemonStats struct {
	BaseStat int
	Effort   int
	Stat     SlotItem
}

type Pokemon struct {
	ID             int
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Types          []PokemonType
	Stats          []PokemonStats
}

func FromResponseToPokemon(resPokemon pokeapi.PokemonRes) Pokemon {
	modelTypes := make([]PokemonType, len(resPokemon.Types))
	modelStats := make([]PokemonStats, len(resPokemon.Stats))
	for i, resType := range resPokemon.Types {
		modelTypes[i] = PokemonType{
			Name: resType.Type.Name,
			URL:  resType.Type.URL,
		}
	}

	for i, resStat := range resPokemon.Stats {
		modelStats[i] = PokemonStats{
			BaseStat: resStat.BaseStat,
			Effort:   resStat.Effort,
			Stat: SlotItem{
				Name: resStat.Stat.Name,
				URL:  resStat.Stat.URL,
			},
		}
	}

	return Pokemon{
		ID:             resPokemon.ID,
		Name:           resPokemon.Name,
		BaseExperience: resPokemon.BaseExperience,
		Height:         resPokemon.Height,
		Weight:         resPokemon.Weight,
		Types:          modelTypes,
		Stats:          modelStats,
	}
}
