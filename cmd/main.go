package main

import (
	"bufio"
	"creditcard/internal/generate"
	"creditcard/internal/validate"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "No commands provided")
		os.Exit(1)
	}

	for _, arg := range args {
		switch arg {
		case "validate":
			if len(args) < 2 { // args[0] = "validate" len = 1
				fmt.Fprintln(os.Stderr, "No flags or cards provided with [validate] command")
				os.Exit(1)
			}
			if args[1] == "--stdin" { // handle --stdin flag
				if len(args) > 2 { // check for extra args after --stdin flag
					fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin")
					os.Exit(1)
				}
				var cards []string
				scanner := bufio.NewScanner(os.Stdin)
				for scanner.Scan() { // iterates by lines while it returns true. If we have 1 line so only 1 iteration
					line := scanner.Text()         // we got here everything that is read form stdin
					line = strings.TrimSpace(line) // remove whitespase and skip empty lines
					if line != "" {                // while line has smth indside
						fields := strings.Fields(line) // splits by whitespaces so it splits a string into a slice of strings
						cards = append(cards, fields...)
					}
				}
				validate.Validate(cards...)
			} else { // if it's not --stdin that means card numbers expected
				var cards []string
				cards = append(cards, args[1:]...)
				validate.Validate(cards...)
			}
		case "generate":
			if len(args) < 2 { // if only generate argument met
				fmt.Fprintln(os.Stderr, "No flags or cards provided with [generate] command")
				os.Exit(1)
			}
			if args[1] == "--pick" { // if --pick argument met
				if len(args) > 3 || len(args) == 2 { // if we have one more card: "generate --pick 444000000* 4301100121*" or just "generate --pick"
					fmt.Fprintln(os.Stderr, "Incorrect usage of --pick")
					os.Exit(1)
				}
				card := args[2] // card is a third argument
				cards := generate.Generate(card)
				randomIndex := rand.Intn(len(cards)) // take random index from slice of cards
				randomCard := cards[randomIndex]
				fmt.Fprintln(os.Stdout, randomCard)
				os.Exit(0)
			}
			if len(args) > 2 {
				fmt.Fprintln(os.Stderr, "Too many arguments passed, only single entry allowed")
				os.Exit(1)
			}
			// if args[1] is a card so process by default
			card := args[1]
			cards := generate.Generate(card)
			for _, c := range cards {
				fmt.Fprintln(os.Stdout, c)
			}
			os.Exit(0)
		case "information":
		case "issue":
		default:
			fmt.Fprintf(os.Stderr, "Incorrect command found: %v\n", arg)
			os.Exit(1)
		}
	}
}
