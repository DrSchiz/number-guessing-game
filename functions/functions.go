package functions

import (
	"fmt"
	"os"
)

func Game(num int, repeat int) {
	var userNum int
	for i := 1; i <= repeat; i++ {
		fmt.Println("Введите ваше число:")
		fmt.Fscanln(os.Stdin, &userNum)
		if userNum != num {
			checkLowerOrHigher(num, userNum)
			fmt.Printf("осталось %d попыток\n", repeat-i)
		} else {
			fmt.Println("Вы угадали число!")
			os.Exit(1)
		}
	}
	fmt.Println("Попытки закончились!")
}

func checkLowerOrHigher(num int, userNum int) {
	if num > userNum {
		fmt.Printf("Неверно! Загаданное число больше %d\n", userNum)
	}
	if num < userNum {
		fmt.Printf("Неверно! Загаданное число меньше %d\n", userNum)
	}
}
