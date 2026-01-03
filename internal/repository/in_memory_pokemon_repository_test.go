package repository

import (
	"testing"

	"github.com/lmilojevicc/pokedex/internal/models"
)

func TestInMemoryPokemonRepository_Lifecycle(t *testing.T) {
	repo := NewInMemoryPokemonRepository()
	pokemon := models.Pokemon{
		ID:   1,
		Name: "bulbasaur",
	}

	t.Run("Add pokemon to in-memory db", func(t *testing.T) {
		err := repo.AddPokemon(pokemon)
		if err != nil {
			t.Fatalf("failed to add pokemon: %v", err)
		}
	})

	t.Run("Get pokemon from in-memory db", func(t *testing.T) {
		got, err := repo.GetPokemon("bulbasaur")
		if err != nil {
			t.Errorf("failed to get pokemon: %v", err)
		}
		if got.Name != pokemon.Name {
			t.Errorf("got %v, want %v", got.Name, pokemon.Name)
		}
	})

	t.Run("Delete pokemon from in-memory db", func(t *testing.T) {
		ok, err := repo.DeletePokemon("bulbasaur")
		if err != nil {
			t.Errorf("failed to delete pokemon: %v", err)
		}

		if !ok {
			t.Errorf("expected to delete pokemon: %v", err)
		}

		_, err = repo.GetPokemon("bulbasaur")
		if err == nil {
			t.Error("expected error getting deleted pokemon, got nil")
		}
	})
}
