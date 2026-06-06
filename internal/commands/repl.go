package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/mohamednaga7/pokedex/internal/config"
	"github.com/mohamednaga7/pokedex/internal/dtos"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *config.Config) error
}

var availableCommands map[string]cliCommand

func init() {
	availableCommands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Display next 20 location areas",
			callback:    fetchNextLocationAreas,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 location areas",
			callback:    fetchPreviousLocationAreas,
		},
	}
}

func CleanInput(text string) []string {
	words := strings.Split(strings.TrimSpace(text), " ")
	var result []string
	for _, word := range words {
		if strings.TrimSpace(word) == "" {
			continue
		}
		result = append(result, word)
	}
	return result
}

func commandExit(_ *config.Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config.Config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for name, command := range availableCommands {
		fmt.Printf("  %s - %s\n", name, command.description)
	}
	return nil
}

func fetchNextLocationAreas(config *config.Config) error {
	url := "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	if config.Next != "" {
		url = config.Next
	}

	resp, err := fetchLocationAreas(url, config)
	if err != nil {
		return err
	}

	printLocationAreas(resp.Results)

	config.Next = resp.Next
	config.Previous = resp.Previous

	return nil
}

func fetchPreviousLocationAreas(config *config.Config) error {
	url := "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	if config.Previous != "" {
		url = config.Previous
	}

	resp, err := fetchLocationAreas(url, config)
	if err != nil {
		return err
	}

	printLocationAreas(resp.Results)

	config.Next = resp.Next
	config.Previous = resp.Previous

	return nil
}

func fetchLocationAreas(url string, config *config.Config) (dtos.LocationAreaAPIResponse, error) {
	fmt.Println("Fetching location areas from URL:", url)

	storedValue, ok := config.Cache.Get(url)
	if ok {
		if responseBody, err := decodeLocationAreasResponse(storedValue); err == nil {
			return responseBody, nil
		}
	}

	resp, err := http.Get(url)
	if err != nil {
		return dtos.LocationAreaAPIResponse{}, err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println("Error closing response body:", err)
		}
	}(resp.Body)

	responseBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return dtos.LocationAreaAPIResponse{}, err
	}

	responseBody, err := decodeLocationAreasResponse(responseBytes)
	if err != nil {
		return dtos.LocationAreaAPIResponse{}, err
	}

	config.Cache.Add(url, responseBytes)

	return responseBody, nil
}

func decodeLocationAreasResponse(responseBytes []byte) (dtos.LocationAreaAPIResponse, error) {
	var responseBody dtos.LocationAreaAPIResponse

	if err := json.Unmarshal(responseBytes, &responseBody); err != nil {
		return dtos.LocationAreaAPIResponse{}, err
	}

	return responseBody, nil
}

func printLocationAreas(locationAreas []dtos.LocationArea) {
	fmt.Printf("Found %d location areas\n", len(locationAreas))
	for _, locationArea := range locationAreas {
		fmt.Printf("  %s\n", locationArea.Name)
	}

}
