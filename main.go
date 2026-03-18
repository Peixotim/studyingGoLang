package main

import (
	"fmt"
)

func sum(x int, y int) int {
	return x + y
}

func subtract(x int, y int) int {
	return x - y
}

func multiply(x int, y int) int {
	return x * y
}

func divide(x int, y int) int {
	return x / y
}

func main() {
	resultSum := sum(10, 20)
	resultSubtract := subtract(30, 10)
	resultMultiply := multiply(10, 10)
	resultDivide := divide(40, 20)
	fmt.Println("Calculando valor da soma", resultSum)
	fmt.Println("Calculando valor da subtracao", resultSubtract)
	fmt.Println("Calculado valor da multiplicacao", resultMultiply)
	fmt.Println("Calculando valor da divisao", resultDivide)
}
