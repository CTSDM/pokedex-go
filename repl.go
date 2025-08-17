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
	callback    func(cfg *config, optional []string) error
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

func replMain(cfg *config, cliInput string) error {
	mainCommand, options := getInputs(cliInput)
	command, ok := getCommands()[mainCommand]
	if !ok {
		fmt.Println("Unkown command")
		return nil
	} else {
		err := command.callback(cfg, options)
		if err != nil {
			return err
		}
	}
	return nil
}

func getInputs(cliInput string) (string, []string) {
	totalInputs := strings.Fields(cliInput)
	if len(totalInputs) == 0 {
		return "", []string{}
	} else if len(totalInputs) == 1 {
		return totalInputs[0], []string{}
	}
	return totalInputs[0], totalInputs[1:]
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
			callback:    commandMapForward,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 different locations each time the command is called",
			callback:    commandMapBackward,
		},
		"explore": {
			name:        "explore",
			description: "List all the pokemons located in the given area. Usage explore <area_name>",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Throws a pokeball to the given pokemon! Chances to capture the pokemon depends on its base experience.",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Display some basic information about the Pokemon caught.",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display the name of all the pokemon that have been caught.",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	result := strings.Fields(strings.ToLower(text))
	return result
}
