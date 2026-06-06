package commands

import (
	"fmt"

	"github.com/mohamednaga7/pokedex/internal/config"
)

func ExecuteCommand(input string, appConfig *config.Config) {
	command, ok := availableCommands[input]
	if !ok {
		fmt.Println("Unknown command")
		return
	}

	err := command.callback(appConfig)
	if err != nil {
		fmt.Println(err)
	}
}
