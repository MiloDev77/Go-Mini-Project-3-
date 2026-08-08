package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	/* Stars Triangle Pattern (Right-angled)
	for i := 1; i <= 5; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	} */

	/* Stars Triangle Pattern (Pyramid)
	for i := 1; i <= 5; i++ {
		for j := 1; j <= (5 - i); j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= (2*i)-1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	} */

	// Prime Number Checker
	var number int
	readline := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\nInsert a number to check prime number : ")
		value, err := readline.ReadString('\n')
		value = strings.TrimSpace(value)

		number, err = strconv.Atoi(value)
		if err != nil {
			fmt.Println("Invalid type data/not a number. Please insert valid number (example 61)")
			continue
		}

		break
	}

	primeNumber := [...]int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61}

	var text string
	for _, val := range primeNumber {
		if number == val {
			continue
		} else if number%val == 0 {
			text = "This number is not a prime number ❌"
			break
		}
		continue
	}

	if number < primeNumber[0] {
		text = "This number is not a prime number ❌"
	}

	if len(text) == 0 {
		text = "This number is a prime number ✅"
	}

	fmt.Println(text)
}
