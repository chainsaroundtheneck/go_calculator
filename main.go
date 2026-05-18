package main

import "fmt"

func main() {
	var a float64
	fmt.Println("Введите первое число")
	fmt.Scan(&a)
	fmt.Println("Введите операцию (+, -, *, /):")
	var op string
	fmt.Scan(&op)
	fmt.Println("Введите второе число")
	var b float64
	fmt.Scan(&b)

	var result float64
	
	switch op {
case "+":
	result = a + b
	

case "-":
	result = a - b

case "*":
	result = a * b

case "/":
	if b == 0 {
        fmt.Println("Ошибка: деление на ноль не возможно")
        return
	}

	result = a / b

default:
	fmt.Println("Неизвестная операция")
	
	return

}

fmt.Println("Ваше число:", result)

}

