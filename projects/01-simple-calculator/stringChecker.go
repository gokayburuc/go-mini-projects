package simplecalculator

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadNumber(userprompt string) float64 {

	// read the data input from user
	reader := bufio.NewReader(os.Stdin)

	// loop
	for {

		//
		fmt.Print(userprompt)

		// newline delimiter user string data
		userinput, _ := reader.ReadString('\n') // WARN: write with ' single quote

		// trim the white space in userinput
		userinput = strings.TrimSpace(userinput)

		// converts the string into the float in 64bit size
		num, err := strconv.ParseFloat(userinput, 64)

		if err != nil {

			fmt.Println("Please enter valid number")

			// WARN: here we cannot use log.Fatal because of os.Exit() method
			// log.Fatal("Please enter valid number",err)

			continue
		}

		return num
	}
}

func ExecuteStringToFloatConverter() {
	num1 := ReadNumber("Enter first number:")
	num2 := ReadNumber("Enter second number:")
	fmt.Println("Sum:", num1+num2)
}
