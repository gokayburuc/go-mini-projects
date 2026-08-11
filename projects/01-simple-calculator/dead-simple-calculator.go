package simplecalculator

import (
	"bufio"
	"fmt"
	"os"
)

func DeadSimpleCalculator() {
	var num1, num2 float64
	var operator string

	// getting standart input from the user into a buffer
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Simple Go Calculator ===")

	// creates endless loop
	for {
		fmt.Print("\nEnter first number: ")
		fmt.Scanln(&num1)

		fmt.Print("Enter operator (+, -, *, /): ")
		fmt.Scanln(&operator)

		fmt.Print("Enter second number: ")
		fmt.Scanln(&num2)

		switch operator {
		case "+":

			// TODO: %.2f syntax - 2 digits after dot and float
			fmt.Printf("Result: %.2f\n", num1+num2)
		case "-":
			fmt.Printf("Result: %.2f\n", num1-num2)
		case "*":
			fmt.Printf("Result: %.2f\n", num1*num2)
		case "/":
			if num2 == 0 {
				fmt.Println("Error: Division by zero!")
			} else {
				fmt.Printf("Result: %.2f\n", num1/num2)
			}
		default:

			// if non digit input comes works this branch
			fmt.Println("Invalid operator!")
		}

		fmt.Print("Press ENTER to continue (Ctrl+C to quit)...")
		reader.ReadString('\n')
		reader.ReadString('\n')
	}
}
