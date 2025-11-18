package validate

import (
	"fmt"
	"os"
)

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var digits []rune
	negative := false

	if n < 0 {
		negative = true
		n = -n
	}

	for n > 0 {
		d := n % 10
		digits = append(digits, rune('0'+d))
		n /= 10
	}

	if negative {
		digits = append(digits, '-')
	}

	// Reverse the digits
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}

	return string(digits)
}

func Atoi(s string) int {
	result := 0

	for _, ch := range s {
		result = result*10 + int(ch-'0')
	}

	return result
}

func IsValid(s ...string) {
	for _, card := range s {
		if len(card) < 13 { // check for lenght of card
			fmt.Fprintln(os.Stderr, "INCORRECT") // prints INCORRECT to stderr
			os.Exit(1)
		}
		if len(card) > 16 {
			fmt.Fprintln(os.Stderr, "INCORRECT") // prints INCORRECT to stderr
			os.Exit(1)
		}
		for _, cardSymbol := range card {
			if !(cardSymbol >= '0' && cardSymbol <= '9') { // only numbers are allowed in cards
				fmt.Fprintln(os.Stderr, "INCORRECT") // prints INCORRECT to stderr
				os.Exit(1)
			}
		}

		var arr []int                      // array for nums to be doubled
		var arrayNotDoubledNumsSum int = 0 // sum for not doubled nums

		for i, r := range card {
			if i%2 == 0 {
				arr = append(arr, Atoi(string(r))*2) // even and doubled for Luhn check
			} else {
				arrayNotDoubledNumsSum += Atoi(string(r))
			}
		}

		var new_arr []int
		var twoDigitNumSummedAsOne []int

		for _, num := range arr {
			if num >= 10 {
				strForNum := Itoa(num)
				runed_str := []rune(strForNum)
				new_num1 := Atoi(string(runed_str[0]))
				new_num2 := Atoi(string(runed_str[1]))
				sum := new_num1 + new_num2
				twoDigitNumSummedAsOne = append(twoDigitNumSummedAsOne, sum) // splitted two digit nums and summed as one digit num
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
		fmt.Println(totalSum)

		if !(totalSum%10 == 0) {
			fmt.Fprintln(os.Stderr, "INCORRECT") // prints INCORRECT to stderr
			os.Exit(1)
		}

	}

	os.Exit(0)
}
