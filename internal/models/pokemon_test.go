package models

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lmilojevicc/pokedex/internal/pokeapi"
)

func TestConvertPokemon(t *testing.T) {
	cases := []struct {
		name     string
		response pokeapi.PokemonRes
	}{
		{
			name: "Bulbasaur Success",
			response: pokeapi.PokemonRes{
				ID:             1,
				Name:           "bulbasaur",
				BaseExperience: 64,
				Height:         7,
				Weight:         69,
				Types: []pokeapi.PokemonType{
					{
						Slot: 1,
						Type: pokeapi.NamedAPIResource{
							Name: "grass",
							URL:  "https://pokeapi.co/api/v2/type/12/",
						},
					},
					{
						Slot: 2,
						Type: pokeapi.NamedAPIResource{
							Name: "poison",
							URL:  "https://pokeapi.co/api/v2/type/4/",
						},
					},
				},
				Stats: []pokeapi.PokemonStat{
					{
						BaseStat: 45,
						Effort:   0,
						Stat: pokeapi.NamedAPIResource{
							Name: "hp",
							URL:  "https://pokeapi.co/api/v2/stat/1/",
						},
					},
					{
						BaseStat: 49,
						Effort:   0,
						Stat: pokeapi.NamedAPIResource{
							Name: "attack",
							URL:  "https://pokeapi.co/api/v2/stat/2/",
						},
					},
					{
						BaseStat: 49,
						Effort:   0,
						Stat: pokeapi.NamedAPIResource{
							Name: "defense",
							URL:  "https://pokeapi.co/api/v2/stat/3/",
						},
					},
					{
						BaseStat: 65,
						Effort:   1,
						Stat: pokeapi.NamedAPIResource{
							Name: "special-attack",
							URL:  "https://pokeapi.co/api/v2/stat/4/",
						},
					},
					{
						BaseStat: 65,
						Effort:   0,
						Stat: pokeapi.NamedAPIResource{
							Name: "special-defense",
							URL:  "https://pokeapi.co/api/v2/stat/5/",
						},
					},
					{
						BaseStat: 45,
						Effort:   0,
						Stat: pokeapi.NamedAPIResource{
							Name: "speed",
							URL:  "https://pokeapi.co/api/v2/stat/6/",
						},
					},
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("Test Case %s", c.name), func(t *testing.T) {
			pokemon := FromResponseToPokemon(c.response)

			assert.Equal(t, pokemon.ID, c.response.ID)
			assert.Equal(t, pokemon.Name, c.response.Name)
			assert.Equal(t, pokemon.BaseExperience, c.response.BaseExperience)
			assert.Equal(t, pokemon.Weight, c.response.Weight)
			assert.Equal(t, pokemon.Height, c.response.Height)

			expectedTypes := make([]PokemonType, len(c.response.Types))
			for i, rt := range c.response.Types {
				expectedTypes[i] = PokemonType{Name: rt.Type.Name, URL: rt.Type.URL}
			}
			assert.Equal(t, expectedTypes, pokemon.Types)

			expectedStats := make([]PokemonStats, len(c.response.Stats))
			for i, rs := range c.response.Stats {
				expectedStats[i] = PokemonStats{
					BaseStat: rs.BaseStat,
					Effort:   rs.Effort,
					Stat: SlotItem{
						Name: rs.Stat.Name,
						URL:  rs.Stat.URL,
					},
				}
			}
			assert.Equal(t, expectedStats, pokemon.Stats)
		})
	}
}
