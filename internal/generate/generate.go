package generate

func Generate(s ...string) int {
	countAsterisk := 0
	for _, card := range s {
		// var isValid bool = true
		if len(card) < 13 || len(card) > 16 {
			// isValid = false
		}
		for i := 0; i < len(card); i++ { // check for number of asterisks(*)
			if card[len(card)-1-i] == '*' && i <= 3 {
				countAsterisk++
			} else {
				// isValid = false
			}
		}
	}
	return countAsterisk
}
