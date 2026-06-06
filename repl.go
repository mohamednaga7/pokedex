package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type Config struct {
	Next     string
	Previous string
}

type LocationAreaAPIResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config) error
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

func cleanInput(text string) []string {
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

func commandExit(config *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n")
	for name, command := range availableCommands {
		fmt.Printf("  %s - %s\n", name, command.description)
	}
	return nil
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func fetchNextLocationAreas(config *Config) error {
	url := "https://pokeapi.co/api/v2/location-area"

	if config.Next != "" {
		url = config.Next
	}

	resp, err := fetchLocationAreas(url)
	if err != nil {
		return err
	}

	printLocationAreas(resp.Results)

	config.Next = resp.Next
	config.Previous = resp.Previous

	return nil
}

func fetchPreviousLocationAreas(config *Config) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if config.Previous != "" {
		url = config.Previous
	}

	resp, err := fetchLocationAreas(url)
	if err != nil {
		return err
	}

	printLocationAreas(resp.Results)

	config.Next = resp.Next
	config.Previous = resp.Previous

	return nil
}

func fetchLocationAreas(url string) (LocationAreaAPIResponse, error) {
	fmt.Println("Fetching location areas from URL:", url)
	resp, err := http.Get(url)
	if err != nil {
		return LocationAreaAPIResponse{}, err
	}

	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)

	var responseBody LocationAreaAPIResponse

	if err = decoder.Decode(&responseBody); err != nil {
		return LocationAreaAPIResponse{}, err
	}

	return responseBody, nil
}

func printLocationAreas(locationAreas []LocationArea) {
	fmt.Printf("Found %d location areas\n", len(locationAreas))
	for _, locationArea := range locationAreas {
		fmt.Printf("  %s\n", locationArea.Name)
	}

}
