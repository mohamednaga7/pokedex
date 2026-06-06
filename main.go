package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/mohamednaga7/pokedex/internal/commands"
	"github.com/mohamednaga7/pokedex/internal/config"
	"github.com/mohamednaga7/pokedex/internal/dtos"
	"github.com/mohamednaga7/pokedex/internal/pokecache"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cache := pokecache.NewCache(30 * time.Minute)

	appConfig := config.Config{
		Cache:   cache,
		Pokedex: make(map[string]dtos.Pokemon),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := commands.CleanInput(input)

		if len(cleanedInput) == 0 {
			continue
		}

		if len(cleanedInput) > 0 {
			commands.ExecuteCommand(cleanedInput, &appConfig)
		}
	}
}
