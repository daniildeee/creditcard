package information

import (
	"bufio"
	"creditcard/internal/validate"
	"os"
)

type CardInfo struct {
	CardNumber string
	IsValid    string
	Brand      string
	Issuer     string
}

func GetInfo(brandsPath string, issuersPath string, cards ...string) ([]CardInfo, bool) {
	var IsEverythingOK bool = true // var for checking errors
	var infos []CardInfo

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

	for _, card := range cards { // iterates over cards
		validity := validate.ValidateNoExit(card) // check for validity
		var isValid string                        // var for isValid field
		brand := "-"                              // if not found brand is "-"
		foundBrand := false                       // by default is false cause not reassigned
		issuer := "-"                             // if not found issuer is "-"
		foundIssuer := false                      // by default is false cause not reassigned

		for key, value := range mapB { // check for brand
			if len(key) < len(card) && key == card[:len(key)] {
				brand = value
				foundBrand = true
				break
			}
		}
		if !foundBrand {
			IsEverythingOK = false
		}

		for key, value := range mapI { // check for issuer
			if len(key) < len(card) && key == card[:len(key)] {
				issuer = value
				foundIssuer = true
				break
			}
		}
		if !foundIssuer {
			IsEverythingOK = false
		}

		if validity && brand != "-" && issuer != "-" {
			isValid = "yes"
		} else if validity && brand != "-" {
			isValid = "no"
			issuer = "-"
			IsEverythingOK = false
		} else if validity && issuer != "-" {
			isValid = "no"
			brand = "-"
			IsEverythingOK = false
		} else {
			isValid = "no"
			brand = "-"
			issuer = "-"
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
