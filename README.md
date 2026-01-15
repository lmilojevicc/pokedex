# 🎮 Go Pokedex

A REPL command-line application for interacting with the Pokemon world through the [PokeAPI](https://pokeapi.co/).

## 🚀 Features

- **Explore locations** - Browse through different location areas in the Pokemon world with pagination
- **Find Pokemon** - Explore areas to discover wild Pokemon
- **Catch Pokemon** - Attempt to catch Pokemon with a probability-based catch mechanism
- **Inspect Pokemon** - View detailed stats and information about your caught Pokemon
- **View your Pokedex** - See all Pokemon you've caught
- **Built-in caching** - Reduces API calls and improves performance

## 🎯 Available Commands

| Command             | Description                                                           |
| ------------------- | --------------------------------------------------------------------- |
| `help`              | Displays a help message with all available commands                   |
| `exit`              | Exit the Pokedex application                                          |
| `map`               | Displays the names of the next 20 location areas in the Pokemon world |
| `mapb`              | Displays the names of the previous 20 location areas                  |
| `explore <area>`    | Explores the provided area looking for Pokemon                        |
| `catch <pokemon>`   | Attempts to catch the specified Pokemon                               |
| `inspect <pokemon>` | Inspects a Pokemon from your pokedex (must be caught first)           |
| `pokedex`           | Displays all Pokemon you've caught                                    |

## 📖 Learning Outcomes & Technologies

- **Consuming REST APIs:** Utilizing Go's `net/http` client to make HTTP requests and `encoding/json` to parse JSON responses from external sources.
- **Building Interactive CLIs:** Implementing a Read-Eval-Print Loop (REPL) using `bufio` for standard I/O to handle continuous user interaction.
- **Performance Optimization via Caching:** Reducing API load by implementing a custom in-memory cache. This includes thread-safe operations using `sync.Mutex` and automatic expiration handling.
- **Concurrent Programming:** Leveraging Go's concurrency model with goroutines to manage background tasks, such as the cleanup of expired cache entries.
- **Software Architecture:** Applying clean architecture principles like Domain Modeling to separate API types from internal logic and the Repository Pattern for data storage abstraction.
- **Testing:** Ensuring reliability through unit tests for core components using the `testify` library.

## 🛠️ Project Structure

```
go-pokedex/
├── cmd/
│   └── pokedex/
│       └── main.go          # Application entry point
├── internal/
│   ├── commands/
│   │   ├── builtins.go      # Built-in commands (help, exit)
│   │   ├── commands.go      # Command definitions and configuration
│   │   └── external.go      # API integration commands (map, explore, catch, etc.)
│   ├── models/
│   │   ├── pokemon.go       # Pokemon domain models
│   │   └── pokemon_test.go  # Model tests
│   ├── pokeapi/
│   │   ├── cache.go         # In-memory cache with TTL
│   │   ├── cache_test.go    # Cache tests
│   │   └── types.go         # API response types
│   ├── repl/
│   │   ├── repl.go          # REPL implementation
│   │   └── repl_test.go     # REPL tests
│   └── repository/
│       ├── pokemon_repository.go         # Repository interface
│       ├── in_memory_pokemon_repository.go # In-memory implementation
│       └── in_memory_pokemon_repository_test.go # Repository tests
├── go.mod
└── README.md
```

## 🎮 How to Play

1. **Browse locations** - Use `map` and `mapb` to navigate through different areas
2. **Explore an area** - Use `explore <area-name>` to find Pokemon in that area
3. **Catch a Pokemon** - Use `catch <pokemon-name>` to try catching it
   - The catch probability is based on the Pokemon's base experience
   - Higher base experience = harder to catch!
4. **Inspect your Pokemon** - Use `inspect <pokemon-name>` to view detailed stats
5. **View your collection** - Use `pokedex` to see all caught Pokemon

### 📝 Example Session

```bash
Welcome to Pokedex! Type 'help' to find out about available commands
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...
Pokedex > explore canalave-city-area
Exploring canalave-city-area...
Found Pokemon:
- pikachu
- magikarp
- gyarados
Pokedex > catch magikarp
Throwing a Pokeball at magikarp...
Caught magikarp!
Pokedex > inspect magikarp
Name: magikarp
Base Experience: 40
Weight: 100
Height: 9
Types:
- Type: water
  More information on water type at: https://pokeapi.co/api/v2/type/10/
Stats:
- hp: 20
  More information on hp stat at: https://pokeapi.co/api/v2/stat/1/
- attack: 10
  More information on attack stat at: https://pokeapi.co/api/v2/stat/2/
Pokedex > pokedex
Your Pokedex:
- magikarp
Pokedex > exit
Closing the Pokedex... Goodbye!
```

## 🔧 Installation & Usage

### Build from source

```bash
# Clone the repository
git clone https://github.com/lmilojevicc/pokedex.git
cd pokedex

# Build the application
go build -o pokedex cmd/pokedex/main.go

# Run the application
./pokedex
```

### Or use go run

```bash
go run cmd/pokedex/main.go
```

## 🧪 Testing

Run the test suite:

```bash
go test ./...
```

## 🙏 Acknowledgments

- [PokeAPI](https://pokeapi.co/) for providing the Pokemon data API
