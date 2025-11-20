package main

import (
	"bufio"
	"creditcard/internal/validate"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No commands provided")
		os.Exit(0)
	}

	for i, arg := range args {
		switch arg {
		case "validate":
			if len(args[1:]) == 0 { // args[0] = "validate" that's why we use args[1:]
				fmt.Fprintln(os.Stderr, "No flags or cards provided")
				os.Exit(1)
			}
			if i+1 < len(args) && args[i+1] == "--stdin" { // handle --stdin flag
				var cards []string
				scanner := bufio.NewScanner(os.Stdin)
				for scanner.Scan() { // iterates by lines while it returns true. If we have 1 line so only 1 iteration
					line := scanner.Text()         // we got here everything that is read form stdin
					line = strings.TrimSpace(line) // remove whitespase and skip empty lines
					if line != "" {                // while line has smth indside
						fields := strings.Fields(line) // splits by whitespaces so it split a string into a slice of strings
						cards = append(cards, fields...)
					}
				}
				fmt.Println(cards) // Just for check
				validate.Validate(cards...)
			} else { // if it's not --stdin that means card numbers expected
				var cards []string
				for _, card := range args[1:] {
					cards = append(cards, card)
				}
				fmt.Println(cards) // Just for check
				validate.Validate(cards...)
			}
		case "generate":
		case "information":
		case "issue":
		default:
			if arg != "--stdin" && arg != "--pick" && arg != "validate" {
				fmt.Fprintf(os.Stderr, "Incorrect command found: %v\n", arg)
			}
		}
	}
}
