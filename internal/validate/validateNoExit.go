package validate

import (
	"strconv"
)

func ValidateNoExit(card string) bool {
	if len(card) < 13 || len(card) > 16 { // check for lenght of card
		return false
	}
	for _, cardSymbol := range card {
		if !(cardSymbol >= '0' && cardSymbol <= '9') { // only numbers are allowed in cards
			return false
		}
	}

	// Luhn Algorithm starts here
	var arr []int                      // array for nums to be doubled
	var arrayNotDoubledNumsSum int = 0 // sum for the rest nums

	// reverse card string here
	reversed := ""

	for i := len(card) - 1; i >= 0; i-- {
		reversed += string(card[i])
	}
	for i, r := range reversed {
		if i%2 != 0 {
			arr = append(arr, int(r-'0')*2) // odd of reversed and doubled for Luhn check
		} else {
			arrayNotDoubledNumsSum += int(r - '0')
		}
	}

	var new_arr []int
	var twoDigitNumSummedAsOne []int

	for _, num := range arr {
		if num >= 10 {
			strForNum := strconv.Itoa(num) // convert to str to split into 2 digits
			runed_str := []rune(strForNum)
			new_num1 := int(runed_str[0] - '0')
			new_num2 := int(runed_str[1] - '0')
			sum := new_num1 + new_num2
			twoDigitNumSummedAsOne = append(twoDigitNumSummedAsOne, sum) // splitted two digits and summed as one digit num
		} else {
			new_arr = append(new_arr, num) // single digit array
		}
	}

	sum1 := 0
	sum2 := 0

	for _, num := range twoDigitNumSummedAsOne {
		sum1 += num
	}
	for _, num := range new_arr {
		sum2 += num
	}

	totalSum := arrayNotDoubledNumsSum + sum1 + sum2

	if !(totalSum%10 == 0) { // Luhn check
		return false
	}
	return true
}
