package information

type CardInfo struct {
	cardNumber string
	isValid    bool
	brand      string
	issuer     string
}

func GetInfo(brandsPath string, issuersPath string, cards ...string) ([]CardInfo, bool) {
	var isValid bool = true // card is valid by default

	for _, card := range cards {
		if len(card) < 13 || len(card) > 16 { // check by lenght
			isValid = false
		}

		for _, cardSymbol := range card {
			if !(cardSymbol >= '0' && cardSymbol <= '9') { // check by symbols
				isValid = false
			}
		}
	}

	return []CardInfo{}, isValid
}
