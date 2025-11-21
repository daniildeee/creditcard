package generate

import (
	"creditcard/internal/validate"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func UniqueCards(cards []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, card := range cards {
		if !seen[card] {
			seen[card] = true
			result = append(result, card)
		}
	}
	return result
}

func Generate(s ...string) {
	hasInvalid := false // flag that indicates that card didnt pass the checks
	countAsterisk := 0
	// var validGeneratedCards []string

	for _, card := range s { // card represents each card in s slice of cards
		var isValid bool = true // true by default

		if len(card) < 13 || len(card) > 16 { // check by lenght
			isValid = false
		}

		for _, cardSymbol := range card {
			if !(cardSymbol >= '0' && cardSymbol <= '9') && cardSymbol != '*' { // check by symbols
				isValid = false
			}
		}

		for i := 0; i < len(card); i++ { // check for number of asterisks(*)
			if i > 3 && card[len(card)-1-i] == '*' { // check for (*) symbol correctness position in card
				isValid = false
			}
			if card[len(card)-1-i] == '*' && i <= 3 { // count (*) symbols in card specifically in the last 4 digits
				countAsterisk++
			}
		}

		if countAsterisk == 0 {
			isValid = false
		}

		if isValid {
			// generation logic here
			cardNoAsterisk := ""
			var generatedAsteriskNums []string
			var generatedSummedCombs []string
			var validatedGeneratedCombs []string

			if countAsterisk == 1 { // "440043018030000*"
				for _, cardSymbol := range card {
					if cardSymbol != '*' {
						cardNoAsterisk += string(cardSymbol)
					}
				}

				for i := 0; i <= 9; i++ { // 0-9
					temp := strconv.Itoa(i)
					generatedAsteriskNums = append(generatedAsteriskNums, temp)      // it holds all nums from 0 - 9
					combination := cardNoAsterisk + generatedAsteriskNums[i]         // we sum it together that give us a combination
					generatedSummedCombs = append(generatedSummedCombs, combination) // add this combination to slice
				}

				for _, comb := range generatedSummedCombs {
					if validate.ValidateNoExit(comb) {
						validatedGeneratedCombs = append(validatedGeneratedCombs, comb)
					}
				}

				for _, comb := range validatedGeneratedCombs {
					fmt.Fprintln(os.Stdout, comb)
				}
			}
			if countAsterisk == 2 { // "44004301803000**"
				for _, cardSymbol := range card {
					if cardSymbol != '*' {
						cardNoAsterisk += string(cardSymbol)
					}
				}

				for i := 0; i <= 99; i++ { // 0-99
					temp := strconv.Itoa(i)
					/*To avoid situations of incorrect card lenght I decided to fill with zeros:
					44004301803003   <-- incorrect because of missing digit here
					440043018030030  <-- correct

					440043018030013
					440043018030021
					*/
					if i < 10 {
						temp += "0"
					}
					generatedAsteriskNums = append(generatedAsteriskNums, temp)
					combination := cardNoAsterisk + generatedAsteriskNums[i]
					generatedSummedCombs = append(generatedSummedCombs, combination)
				}

				for _, comb := range generatedSummedCombs {
					if validate.ValidateNoExit(comb) {
						validatedGeneratedCombs = append(validatedGeneratedCombs, comb)
					}
				}

				// realize removing of repeated cards
				var uniqueCombs []string
				uniqueCombs = UniqueCards(validatedGeneratedCombs)

				// sort in ascending
				sort.Strings(uniqueCombs)

				for _, comb := range uniqueCombs {
					fmt.Fprintln(os.Stdout, comb)
				}
			}
			if countAsterisk == 3 { // "4400430180300***"
				for _, cardSymbol := range card {
					if cardSymbol != '*' {
						cardNoAsterisk += string(cardSymbol)
					}
				}

				for i := 0; i <= 999; i++ { // 0-999
					temp := strconv.Itoa(i)
					if i < 10 {
						temp += "00"
					}
					if i > 9 && i < 100 {
						temp += "0"
					}
					generatedAsteriskNums = append(generatedAsteriskNums, temp)
					combination := cardNoAsterisk + generatedAsteriskNums[i]
					generatedSummedCombs = append(generatedSummedCombs, combination)
				}

				for _, comb := range generatedSummedCombs {
					if validate.ValidateNoExit(comb) {
						validatedGeneratedCombs = append(validatedGeneratedCombs, comb)
					}
				}

				// realize removing of repeated cards
				var uniqueCombs []string
				uniqueCombs = UniqueCards(validatedGeneratedCombs)

				// sort in ascending
				sort.Strings(uniqueCombs)

				for _, comb := range uniqueCombs {
					fmt.Fprintln(os.Stdout, comb)
				}
			}
			if countAsterisk == 4 { // "4400430180300****"
				for _, cardSymbol := range card {
					if cardSymbol != '*' {
						cardNoAsterisk += string(cardSymbol)
					}
				}

				for i := 0; i <= 9999; i++ { // 0-9999
					temp := strconv.Itoa(i)
					if i < 10 {
						temp += "000"
					}
					if i > 9 && i < 100 {
						temp += "00"
					}
					if i > 99 && i < 1000 {
						temp += "0"
					}
					generatedAsteriskNums = append(generatedAsteriskNums, temp)
					combination := cardNoAsterisk + generatedAsteriskNums[i]
					generatedSummedCombs = append(generatedSummedCombs, combination)
				}

				for _, comb := range generatedSummedCombs {
					if validate.ValidateNoExit(comb) {
						validatedGeneratedCombs = append(validatedGeneratedCombs, comb)
					}
				}

				// realize removing of repeated cards
				var uniqueCombs []string
				uniqueCombs = UniqueCards(validatedGeneratedCombs)

				// sort in ascending
				sort.Strings(uniqueCombs)

				for _, comb := range uniqueCombs {
					fmt.Fprintln(os.Stdout, comb)
				}

			}
		} else {
			fmt.Fprintf(os.Stderr, "Incorrect card found to generate: %s\n", card)
			hasInvalid = true
		}
	}

	if hasInvalid {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}
