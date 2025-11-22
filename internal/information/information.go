package information

import (
	"bufio"
	"creditcard/internal/validate"
	"fmt"
	"os"
	"strings"
)

type CardInfo struct {
	CardNumber string
	IsValid    string
	Brand      string
	Issuer     string
}

func Reverse(line string) string {
	parts := strings.Split(line, ":")
	if len(parts) != 2 {
		return ""
	}
	return parts[1] + ":" + parts[0]
}

func GetInfo(brandsPath string, issuersPath string, cards ...string) ([]CardInfo, bool) {
	var IsEverythingOK bool = true // var for checking errors
	var infos []CardInfo

	for _, card := range cards {
		if len(card) < 13 || len(card) > 16 { // check by lenght
			IsEverythingOK = false
		}

		for _, cardSymbol := range card {
			if !(cardSymbol >= '0' && cardSymbol <= '9') { // check by symbols
				fmt.Println("I am 1")
				IsEverythingOK = false
			}
		}
	}

	fileBrands, err := os.Open(brandsPath) // opens file and saves it in var
	if err != nil {
		fmt.Println("I am 2")
		IsEverythingOK = false
	}
	defer fileBrands.Close()

	fileIssuers, err := os.Open(issuersPath) // opens file and saves it in var
	if err != nil {
		fmt.Println("I am 3")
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
		reverse := Reverse(line)
		brands = append(brands, reverse)
	}
	for issuersScanner.Scan() { // extracts line by line and saves it into slice
		line := issuersScanner.Text()
		reverse := Reverse(line)
		issuers = append(issuers, reverse)
	}

	mapB := make(map[string]string)
	mapI := make(map[string]string)
	var brandNum string
	var brandStr string
	var issuerNum string
	var issuerStr string

	for _, brand := range brands {
		for i, ch := range brand {
			if ch == ':' {
				brandStr = brand[i+1:]
				brandNum = brand[:i]
				mapB[brandNum] = brandStr
			}
		}
	}
	for _, issuer := range issuers {
		for i, ch := range issuer {
			if ch == ':' {
				issuerStr = issuer[i+1:]
				issuerNum = issuer[:i]
				mapI[issuerNum] = issuerStr
			}
		}
	}

	for _, card := range cards {
		validity := validate.ValidateNoExit(card) // check for validity
		var isValid string                        // var for isValid field
		var brand string                          // var for brand field
		var issuer string                         // var for issuer field

		for key, value := range mapB { // check for brand
			if len(key) < len(card) {
				if key == card[:len(key)] {
					brand = value
					break
				} else { // if brand doesnt match card begining
					brand = "-"
					IsEverythingOK = false
					fmt.Println("I am 4")
				}
			} else {
				IsEverythingOK = false
				fmt.Println("I am 5")
			}
		}
		for key, value := range mapI { // check for issuer
			if len(key) < len(card) {
				if key == card[:len(key)] {
					issuer = value
					break
				} else { // if brand doesnt match card begining
					issuer = "-"
					IsEverythingOK = false
					fmt.Println("I am 6")
				}
			} else {
				IsEverythingOK = false
			}
		}

		if validity { // check for isValid field
			isValid = "yes"
		} else {
			isValid = "no"
			IsEverythingOK = false
		}

		info := CardInfo{
			CardNumber: card,
			IsValid:    isValid,
			Brand:      brand,
			Issuer:     issuer,
		}

		infos = append(infos, info)

	}

	return infos, IsEverythingOK
}
