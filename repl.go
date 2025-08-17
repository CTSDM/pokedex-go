package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

var commands map[string]cliCommand

func repl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		err := replMain(cfg, scanner.Text())
		if err != nil {
			fmt.Println(err)
		}
	}
}

func replMain(cfg *config, c string) error {
	command, ok := getCommands()[c]
	if !ok {
		fmt.Println("Unkown command")
		return nil
	} else {
		err := command.callback(cfg)
		if err != nil {
			return err
		}
	}
	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays 20 different locations each time the command is called",
			callback:    mapForward,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 different locations each time the command is called",
			callback:    mapBackward,
		},
	}
}

func cleanInput(text string) []string {
	result := strings.Fields(strings.ToLower(text))
	return result
}
