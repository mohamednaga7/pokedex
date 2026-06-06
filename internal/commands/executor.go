package commands

import (
	"fmt"

	"github.com/mohamednaga7/pokedex/internal/config"
)

func ExecuteCommand(input []string, appConfig *config.Config) {
	if len(input) == 0 {
		fmt.Println("No command provided")
		return
	}

	command, ok := availableCommands[input[0]]
	if !ok {
		fmt.Println("Unknown command")
		return
	}

	err := command.callback(appConfig, input[1:]...)
	if err != nil {
		fmt.Println(err)
	}
}
