package main

import (
	"creditcard/internal/validate"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No commands provided")
		os.Exit(0)
	}

	for _, arg := range args {
		switch arg {
		case "validate":
			validate.Validate(args[1:]...)
		case "--stdin":

		}
	}
}
