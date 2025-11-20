package main

import (
	"bufio"
	"creditcard/internal/generate"
	"creditcard/internal/validate"
	"fmt"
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
				fmt.Fprintln(os.Stderr, "No flags or cards provided")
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
			var cards []string
			cards = append(cards, args[1:]...)
			result := generate.Generate(cards...)
			fmt.Println(result)
			os.Exit(0) // Must be implemented in generate func
		case "information":
		case "issue":
		default:
			fmt.Fprintln(os.Stderr, "Incorrect command found")
			os.Exit(1)
		}
	}
}
