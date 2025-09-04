package main

import (
	"fmt"
	"math/rand"
	"number-guess/functions"
	"os"
)

func main() {
	num := rand.Intn(100) + 1
	var choise int

	fmt.Println("Добро пожаловать в игру \"Угадай число\"!")
	fmt.Println("Я загадал число в диапазоне от 1 до 100, тебе нужно его угадать, выбери режим сложности:")
	fmt.Println("1. Лёгкий (10 попыток)")
	fmt.Println("2. Средний (5 попыток)")
	fmt.Println("3. Тяжёлый (3 попытки)")

	fmt.Fscanln(os.Stdin, &choise)

	switch choise {
	case 1:
		functions.Game(num, 10)
	case 2:
		functions.Game(num, 5)
	case 3:
		functions.Game(num, 3)
	}
}
