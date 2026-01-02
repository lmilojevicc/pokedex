package repository

import "github.com/lmilojevicc/pokedex/internal/models"

type PokemonReopsitory interface {
	AddPokemon(pokemon models.Pokemon) error
	GetPokemon(name string) (models.Pokemon, error)
	GetAllPokemons() ([]models.Pokemon, error)
	DeletePokemon(name string) (bool, error)
}
