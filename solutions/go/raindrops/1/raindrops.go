package raindrops

import  "fmt"

func Convert(number int) string {
	var sum string
	if number%3 == 0 {
		sum += "Pling"
	}
	if number%5 == 0 {
		sum += "Plang"
	}
	if number%7 == 0 {
		sum += "Plong"
	}
	if sum != "" {
		return sum
	}
	return fmt.Sprintf("%d", number)
}