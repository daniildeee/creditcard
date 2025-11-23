package issue

import (
	"bufio"
	"creditcard/internal/generate"
	"creditcard/internal/information"
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

func Issue(brandsPath, issuersPath, brandF, issuerF string) (string, bool) {
	var IsEverythingOK bool = true // var for checking errors
	var randomGeneratedCard string

	fileBrands, err := os.Open(brandsPath) // opens file and saves it in var
	if err != nil {
		IsEverythingOK = false
	}
	defer fileBrands.Close()

	fileIssuers, err := os.Open(issuersPath) // opens file and saves it in var
	if err != nil {
		IsEverythingOK = false
	}
	defer fileIssuers.Close()

	// different scanners for each file to be read
	brandsScanner := bufio.NewScanner(fileBrands)
	issuersScanner := bufio.NewScanner(fileIssuers)

	var brands []string
	var issuers []string

	for brandsScanner.Scan() { // extracts line by line and saves it into slice
		line := brandsScanner.Text()
		reverse := information.Reverse(line) // MASTERCARD:51 ---> 51:MASTERCARD
		brands = append(brands, reverse)
	}
	for issuersScanner.Scan() { // extracts line by line and saves it into slice
		line := issuersScanner.Text()
		reverse := information.Reverse(line)
		issuers = append(issuers, reverse)
	}

	mapB := make(map[string]string)
	mapI := make(map[string]string)
	var brandNum string  // future key for mapB
	var brandStr string  // future value for mapB
	var issuerNum string // future key for mapI
	var issuerStr string // future value for mapI

	for _, brand := range brands {
		for i, ch := range brand {
			if ch == ':' {
				brandStr = brand[i+1:]
				brandNum = brand[:i]
				validNum := true
				for _, symbol := range brandNum {
					if !(symbol >= '0' && symbol <= '9') {
						validNum = false
						break
					}
				}
				validStr := true
				for _, symbol := range brandStr {
					if !(symbol >= 'A' && symbol <= 'Z') {
						validStr = false
						break
					}
				}
				if validNum && validStr {
					mapB[brandNum] = brandStr // map is filled with CORRECT brands data
				}
				break
			}
		}
	}
	for _, issuer := range issuers {
		for i, ch := range issuer {
			if ch == ':' {
				issuerStr = issuer[i+1:]
				issuerNum = issuer[:i]
				validNum := true
				for _, symbol := range issuerNum {
					if !(symbol >= '0' && symbol <= '9') {
						validNum = false
						break
					}
				}
				validStr := true
				for _, symbol := range issuerStr {
					if !(symbol >= 'a' && symbol <= 'z') && !(symbol >= 'A' && symbol <= 'Z') && symbol != ' ' {
						validStr = false
						break
					}
				}
				if validNum && validStr {
					mapI[issuerNum] = issuerStr // map is filled with CORRECT issuers data
				}
				break
			}
		}
	}
	// generate here cards based on brandF and issuerF
	// check in mapB and mapI for existance of brandF and issuerF
	foundBrandfInMap := false
	foundIssuerfInMap := false
	var brandDigits string         // var to hold digits that will be used for generating
	var issuerDigits string        // var to hold digits that will be used for generating
	for key, value := range mapB { // in map we have data as: 51:MASTERCARD
		if value == brandF { // so value is MASTERCARD and if it equals to brand
			foundBrandfInMap = true
			brandDigits = key
			break
		}
	}
	for key, value := range mapI { // in map we have data as: 51:MASTERCARD
		if value == issuerF { // so value is MASTERCARD and if it equals to brand
			foundIssuerfInMap = true
			issuerDigits = key
			break
		}
	}

	if foundBrandfInMap && foundIssuerfInMap { // if you found both you start generating cards and then pick only one
		// generation logic here
		// it is because a lenght of brand(4) is less than issuer(440043) and brand is a part of issuer
		if len(brandDigits) <= len(issuerDigits) && brandDigits == issuerDigits[:len(brandDigits)] {
			var str1 string
			/* Below you will see a shit code but it is not my fault. Because the task by itself has a lack of logic. For example if we do a custom card
			so we need to know an allowed lenght for the specific card brand or issuer. But in the task I dont see that we have to set a flag with custom
			lenght. That's why I clearly indicated each case for your cards in example issuers.txt
			*/

			randomMiddle6 := strconv.Itoa(rand.Intn(900000) + 100000)       // 6 digit
			randomMiddle9 := strconv.Itoa(rand.Intn(900000000) + 100000000) // 6 digit

			if issuerDigits == "440043" { // Kaspi Gold
				str1 = issuerDigits + randomMiddle6 + "****" // 16 digit card for Kaspi Gold
			} else if issuerDigits == "404243" {
				str1 = issuerDigits + randomMiddle6 + "****" // 16 digit card for Forte Black
			} else if issuerDigits == "517792" {
				str1 = issuerDigits + randomMiddle6 + "****" // 16 digit card for Forte Blue
			} else if issuerDigits == "440563" {
				str1 = issuerDigits + randomMiddle6 + "****" // 16 digit card for Halyk Bonus
			} else if issuerDigits == "539545" {
				str1 = issuerDigits + randomMiddle6 + "****" // 16 digit card for Jusan Pay
			} else if brandDigits == "34" || brandDigits == "37" {
				str1 = brandDigits + randomMiddle9 + "****" // 15 digit card for AMEX
			} else { // in case of custom issuer found we let it be 14 digit card
				if len(issuerDigits) == 1 {
					str1 = issuerDigits + "000000000" + "****"
				}
				if len(issuerDigits) == 2 {
					str1 = issuerDigits + "00000000" + "****"
				}
				if len(issuerDigits) == 3 {
					str1 = issuerDigits + "0000000" + "****"
				}
				if len(issuerDigits) == 4 {
					str1 = issuerDigits + "000000" + "****"
				}
				if len(issuerDigits) == 5 {
					str1 = issuerDigits + "00000" + "****"
				}
				if len(issuerDigits) == 6 {
					str1 = issuerDigits + "0000" + "****"
				}
				if len(issuerDigits) == 7 {
					str1 = issuerDigits + "000" + "****"
				}
				if len(issuerDigits) == 8 {
					str1 = issuerDigits + "00" + "****"
				}
				if len(issuerDigits) == 9 {
					str1 = issuerDigits + "0" + "****"
				}
			}
			generatedCards := generate.Generate(str1)         // send str1 to generate func and get set of valid generated cards
			randomIndex := rand.Intn(len(generatedCards))     // take random index from slice of cards
			randomGeneratedCard = generatedCards[randomIndex] // card to be returned
		}
	} else { // if not, so you
		fmt.Fprintln(os.Stderr, "Specified --brand[Name] or --issuer[Name] are NOT FOUND in --brands[Path] or --issuers[Path]")
		IsEverythingOK = false
	}

	return randomGeneratedCard, IsEverythingOK
}
