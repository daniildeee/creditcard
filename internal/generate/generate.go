package generate

import (
	"fmt"
	"os"
	"strconv"
)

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
			if countAsterisk == 1 {
				cardNoAsterisk := ""
				var generatedAsteriskNums []int
				var generatedSummedCombs []string
				var validatedGeneratedCombs []string

				for _, cardSymbol := range card {
					if cardSymbol != '*' {
						cardNoAsterisk += string(cardSymbol)
					}
				}

				for i := 0; i <= 9; i++ {
					generatedAsteriskNums = append(generatedAsteriskNums, i)               // it holds all nums from 0 - 9
					combination := cardNoAsterisk + strconv.Itoa(generatedAsteriskNums[i]) // we sum it together that give us a combination
					generatedSummedCombs = append(generatedSummedCombs, combination)       // add this combination to slice
				}
				// i stopped here to check

			}
			if countAsterisk == 2 {
			}
			if countAsterisk == 3 {
			}
			if countAsterisk == 4 {
			}
		} else {
			fmt.Fprintf(os.Stderr, "Incorrect card found: %s\n", card)
			hasInvalid = true
		}
	}

	if hasInvalid {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}
