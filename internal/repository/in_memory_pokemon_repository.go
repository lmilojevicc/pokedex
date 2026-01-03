package repository

import (
	"fmt"
	"sync"

	"github.com/lmilojevicc/pokedex/internal/models"
)

type InMemoryPokemonRepository struct {
	mu      sync.RWMutex
	pokemap map[string]models.Pokemon
}

func NewInMemoryPokemonRepository() *InMemoryPokemonRepository {
	return &InMemoryPokemonRepository{
		pokemap: make(map[string]models.Pokemon),
	}
}

func (r *InMemoryPokemonRepository) AddPokemon(pokemon models.Pokemon) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pokemap[pokemon.Name] = pokemon
	return nil
}

func (r *InMemoryPokemonRepository) GetPokemon(name string) (models.Pokemon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pokemon, ok := r.pokemap[name]
	if !ok {
		return models.Pokemon{}, fmt.Errorf("pokemon %s not found", name)
	}
	return pokemon, nil
}

func (r *InMemoryPokemonRepository) GetAllPokemons() ([]models.Pokemon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pokemons := make([]models.Pokemon, 0, len(r.pokemap))
	for _, pokemon := range r.pokemap {
		pokemons = append(pokemons, pokemon)
	}

	return pokemons, nil
}

func (r *InMemoryPokemonRepository) DeletePokemon(name string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.pokemap[name]
	if !ok {
		return false, fmt.Errorf("pokemon %s not fonud", name)
	}

	delete(r.pokemap, name)

	return true, nil
}
