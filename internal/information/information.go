package information

import (
	"bufio"
	"os"

	"creditcard/internal/validate"
)

type CardInfo struct {
	CardNumber string
	IsValid    string
	Brand      string
	Issuer     string
}

func GetInfo(brandsPath string, issuersPath string, cards ...string) ([]CardInfo, bool) {
	var IsEverythingOK bool = true // var for checking errors
	var infos []CardInfo           // array of structs to be returned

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
		reverse := Reverse(line) // MASTERCARD:51 ---> 51:MASTERCARD
		brands = append(brands, reverse)
	}
	for issuersScanner.Scan() { // extracts line by line and saves it into slice
		line := issuersScanner.Text()
		reverse := Reverse(line)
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
					mapI[issuerNum] = issuerStr // map is filled with issuers data
				}
				break
			}
		}
	}

	for _, card := range cards { // iterates over cards
		validity := validate.ValidateNoExit(card) // check for validity
		var isValid string                        // var for isValid field
		brand := "-"                              // if not found brand is "-"
		foundBrand := false                       // by default is false cause not reassigned
		issuer := "-"                             // if not found issuer is "-"
		foundIssuer := false                      // by default is false cause not reassigned

		for key, value := range mapB { // check for brand
			if len(key) < len(card) && key == card[:len(key)] && key != "" { // for example: key[51] and card[5183838384...] we compare key[51] and card[51]
				brand = value
				foundBrand = true
				break
			}
		}
		if !foundBrand {
			IsEverythingOK = false
		}

		for key, value := range mapI { // check for issuer
			if len(key) < len(card) && key == card[:len(key)] && key != "" {
				issuer = value
				foundIssuer = true
				break
			}
		}
		if !foundIssuer {
			IsEverythingOK = false
		}

		if validity && foundBrand && foundIssuer {
			isValid = "yes"
		} else {
			isValid = "no"
			if !foundBrand {
				brand = "-"
			}
			if !foundIssuer {
				issuer = "-"
			}
			IsEverythingOK = false
		}

		info := CardInfo{ // struct to be appended to infos
			CardNumber: card,
			IsValid:    isValid,
			Brand:      brand,
			Issuer:     issuer,
		}
		infos = append(infos, info)
	}
	return infos, IsEverythingOK
}
