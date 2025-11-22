package generate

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
