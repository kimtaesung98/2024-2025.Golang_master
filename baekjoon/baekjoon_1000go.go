package main

import "fmt"

func main() {
	var num1, num2 float32
	fmt.Scanln(&num1, &num2)
	fmt.Printf("%.2f\n", num1+num2)
}
