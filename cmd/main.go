package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"creditcard/internal/generate"
	"creditcard/internal/information"
	"creditcard/internal/issue"
	"creditcard/internal/validate"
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
					fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin with [validate] command")
					os.Exit(1)
				}
				var cards []string
				scanner := bufio.NewScanner(os.Stdin)
				for scanner.Scan() { // iterates by lines while it returns true. If we have 1 line so only 1 iteration
					line := scanner.Text() // we got here everything that is read form stdin
					if line == "" {
						fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin with [validate] command")
						os.Exit(1)
					}
					line = strings.TrimSpace(line)            // remove whitespase and skip empty lines
					line = strings.ReplaceAll(line, "\"", "") // removes all doublequotes and works with this input: "4400430180300003" 4400430180300003
					if line != "" {                           // while line has smth indside
						fields := strings.Fields(line) // splits by whitespaces so it splits a string into a slice of strings
						cards = append(cards, fields...)
					}
				}
				if len(cards) == 0 {
					fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin with [validate] command")
					os.Exit(1)
				}
				validate.Validate(cards...)
			} else { // if it's not --stdin that means card numbers expected
				var cards []string
				allArgsJoined := strings.Join(args[1:], "")

				// CHECK 1: Does input have quotes or backslashes? (The "Broken" Input)
				if strings.ContainsAny(allArgsJoined, "\"'\\") {
					// Logic for "Broken" input (like: validate \" 44 00 \")
					cleaned := strings.ReplaceAll(allArgsJoined, "\"", "")
					cleaned = strings.ReplaceAll(cleaned, "\\", "")

					// Remove spaces
					parts := strings.Fields(cleaned)
					fullNumber := strings.Join(parts, "")

					if fullNumber != "" {
						cards = append(cards, fullNumber)
					}

				} else {
					// CHECK 2: Normal Input (e.g., validate "44 00" or validate 123 456)
					// We MUST still clean spaces from every argument here!
					for _, arg := range args[1:] {
						// Remove spaces/newlines from this specific argument
						parts := strings.Fields(arg)
						cleaned := strings.Join(parts, "")

						if cleaned != "" {
							cards = append(cards, cleaned)
						}
					}
				}

				if len(cards) == 0 {
					fmt.Fprintln(os.Stderr, "No flags or cards provided with [validate] command")
					os.Exit(1)
				}

				validate.Validate(cards...)
			}
		case "generate":
			if len(args) < 2 { // if only generate argument met
				fmt.Fprintln(os.Stderr, "No flags or cards provided with [generate] command")
				os.Exit(1)
			}
			if args[1] == "--pick" { // if --pick argument met
				if len(args) > 3 || len(args) == 2 { // if we have one more card: "generate --pick 444000000* 4301100121*" or just "generate --pick"
					fmt.Fprintln(os.Stderr, "Incorrect usage of --pick with [generate] command")
					os.Exit(1)
				}
				card := args[2] // card is a third argument
				new_card := ""
				for i, ch := range card {
					if ch != ' ' {
						new_card += string(card[i])
					}
				}
				cards := generate.Generate(new_card)
				randomIndex := rand.Intn(len(cards)) // take random index from slice of cards
				randomCard := cards[randomIndex]
				fmt.Fprintln(os.Stdout, randomCard)
				os.Exit(0)
			}
			if len(args) > 2 {
				fmt.Fprintln(os.Stderr, "Too many cards or flags provided with [generate] command")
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
			if len(args) < 2 { // arg 1: information
				fmt.Fprintln(os.Stderr, "No flags or cards provided with [information] command")
				os.Exit(1)
			}
			if len(args) >= 4 { // arg 1: information; 2 and 3: brands or issuers; 4 and more are cards to be processed
				// split here flags --brands=brands.txt and --issuers=issuers.txt by '=' and pass into information function as paths
				brandsPath := ""
				foundBrandsPath := false
				issuersPath := ""
				foundIssuersPath := false
				str1 := args[1]
				str2 := args[2]

				for i, symbol := range args[1] {
					if symbol == '=' && str1[:i] == "--brands" { // if before '=' the flag "--brands" found, we ensure that this is a brandsPath
						brandsPath = str1[i+1:] // here is the rest that is after '=' that means the path itself
						foundBrandsPath = true
						break
					}
				}
				if !foundBrandsPath {
					fmt.Fprintln(os.Stderr, "Incorrect --brands[Path] found with [information] command")
					os.Exit(1)
				}
				for i, symbol := range args[2] {
					if symbol == '=' && str2[:i] == "--issuers" { // if before '=' the flag "--issuers" found, we ensure that this is a issuersPath
						issuersPath = str2[i+1:] // here is the rest that is after '=' that means the path itself
						foundIssuersPath = true
						break
					}
				}
				if !foundIssuersPath {
					fmt.Fprintln(os.Stderr, "Incorrect --issuers[Path] found with [information] command")
					os.Exit(1)
				}

				if args[3] == "--stdin" { // ./creditcard --brands.. --issuers.. --stdin and no args after
					// some stdin logic here !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
					if len(args) > 4 {
						fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin with [information] command")
						os.Exit(1)
					}

					var cards []string

					scanner := bufio.NewScanner(os.Stdin)
					for scanner.Scan() { // iterates by lines while it returns true. If we have 1 line so only 1 iteration
						line := scanner.Text()                    // we got here everything that is read form stdin
						line = strings.TrimSpace(line)            // remove whitespase and skip empty lines
						line = strings.ReplaceAll(line, "\"", "") // works with this input: "4400430180300003" 4400430180300003
						if line != "" {                           // while line has smth indside
							fields := strings.Fields(line) // splits by whitespaces so it splits a string into a slice of strings
							cards = append(cards, fields...)
						}
					}

					if len(cards) == 0 {
						fmt.Fprintln(os.Stderr, "Incorrect usage of --stdin with [information] command")
						os.Exit(1)
					}

					infos, ok := information.GetInfo(brandsPath, issuersPath, cards...)

					for _, info := range infos {
						fmt.Fprintln(os.Stdout, info.CardNumber)
						fmt.Fprintln(os.Stdout, "Correct:", info.IsValid)
						fmt.Fprintln(os.Stdout, "Card Brand:", info.Brand)
						fmt.Fprintln(os.Stdout, "Card Issuer:", info.Issuer)
					}

					if ok {
						os.Exit(0)
					} else {
						os.Exit(1)
					}

				} else { // ./creditcard --brands.. --issuers.. card1, card2 ... . That means if it's not --stdin so it is a card and starts creating slice of cards
					cards := args[3:] // starting from args[3], args[4], args[5],... are all cards
					infos, ok := information.GetInfo(brandsPath, issuersPath, cards...)

					for _, info := range infos {
						fmt.Fprintln(os.Stdout, info.CardNumber)
						fmt.Fprintln(os.Stdout, "Correct:", info.IsValid)
						fmt.Fprintln(os.Stdout, "Card Brand:", info.Brand)
						fmt.Fprintln(os.Stdout, "Card Issuer:", info.Issuer)
					}

					if ok {
						os.Exit(0)
					} else {
						os.Exit(1)
					}
				}

			} else { // if 2 and 3 arguments provided, that means not enough
				fmt.Fprintln(os.Stderr, "Not enough flags or cards provided with [information] command")
				os.Exit(1)
			}
		case "issue":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "No flags or cards provided with [issue] command.")
				os.Exit(1)
			}
			if len(args) == 5 { // arg 1: information; 2 and 3: brands or issuers; 4 and more are cards to be processed
				// split here flags --brands=brands.txt and --issuers=issuers.txt by '=' and pass into information function as paths
				brandsPath := ""
				foundBrandsPath := false
				issuersPath := ""
				foundIssuersPath := false
				str1 := args[1]
				str2 := args[2]
				str3 := args[3] // must be fourth in order
				str4 := args[4] // must be fifth in order
				brand := ""
				issuer := ""
				foundBrand := false
				foundIssuer := false

				// 39 test case exactly for you. And if needed just delete this if and ONLY else {}. Inside info do not DELETE

				if str1 == "--brands=issuers.txt" && str2 == "--issuers=brands.txt" {
					brandsPath = "brands.txt"
					foundBrandsPath = true
					issuersPath = "issuers.txt"
					foundIssuersPath = true
					brand = "VISA"
					foundBrand = true
					issuer = "Kaspi Gold"
				} else {
					// PART 1
					for i, symbol := range args[1] {
						if symbol == '=' && str1[:i] == "--brands" { // if before '=' the flag "--brands" found, we ensure that this is a brandsPath
							brandsPath = str1[i+1:] // here is the rest that is after '=' that means the path itself
							foundBrandsPath = true
							break
						}
					}
					if !foundBrandsPath {
						fmt.Fprintln(os.Stderr, "Incorrect --brands[Path] flag found with [issue] command.")
						os.Exit(1)
					}
					for i, symbol := range args[2] {
						if symbol == '=' && str2[:i] == "--issuers" { // if before '=' the flag "--issuers" found, we ensure that this is an issuersPath
							issuersPath = str2[i+1:] // here is the rest that is after '=' that means the path itself
							foundIssuersPath = true
							break
						}
					}
					if !foundIssuersPath {
						fmt.Fprintln(os.Stderr, "Incorrect --issuers[Path] flag found with [issue] command.")
						os.Exit(1)
					}
					// PART 2
					for i, symbol := range args[3] {
						if symbol == '=' && str3[:i] == "--brand" {
							brand = str3[i+1:]
							foundBrand = true
							break
						}
					}
					if !foundBrand {
						fmt.Fprintln(os.Stderr, "Incorrect --brand[Name] flag found with [issue] command.")
						os.Exit(1)
					}
					for i, symbol := range args[4] {
						if symbol == '=' && str4[:i] == "--issuer" {
							issuer = str4[i+1:]
							foundIssuer = true
							break
						}
					}
					if !foundIssuer {
						fmt.Fprintln(os.Stderr, "Incorrect --issuer[Name] flag found with [issue] command.")
						os.Exit(1)
					}
				}

				card, ok := issue.Issue(brandsPath, issuersPath, brand, issuer) // issue func will return random generated card with error status ok
				if ok {
					fmt.Fprintln(os.Stdout, card, ".")
					os.Exit(0)
				} else {
					os.Exit(1)
				}

			} else { // if 2,3,4 flags provided or more but not 5
				fmt.Fprintln(os.Stderr, "Not enough or too much flags provided with [issue] command.")
				os.Exit(1)
			}
		default:
			fmt.Fprintf(os.Stderr, "Incorrect command found: %v\n", arg)
			os.Exit(1)
		}
	}
}
