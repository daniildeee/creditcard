package main

import (
	"creditcard/internal/validate"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No credit card numbers provided")
		os.Exit(0)
	}

	if args[0] == "validate" {
		validate.Validate(args[1:]...)
	}
}
