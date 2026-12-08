package main

import (
	"fmt"
	"math"
	"os"
)

func errChecks(err error, n int64) {
	if err != nil {
		fmt.Println("Не удалось прочитать целое число:", err)
		os.Exit(1)
	} else if n < 1 {
		fmt.Println("Ты че тигр,<=0 нельзя!")
		os.Exit(1)
	}

}

func main() {
	var n int64
	fmt.Println("вводи скока чисел,но больше 0!")
	_, err := fmt.Scan(&n)
	errChecks(err, n)

	var min int64 = math.MaxInt64
	var max int64 = math.MinInt64
	var sum int64
	var odd int64
	var even int64

	fmt.Println("вводи сами числа")
	for i := 0; int64(i) < n; i++ {
		var number int64
		_, err := fmt.Scan(&number)
		if err != nil {
			fmt.Println("Не удалось прочитать целое число:", err)
			os.Exit(1)
		}
		if number < min {
			min = number
		}
		if number > max {
			max = number
		}
		if number%2 != 0 {
			odd++
		} else {
			even++
		}
		sum += number

	}

	fmt.Println("Максимум", max, "\nМинимум", min, "\nСумма", sum, "\nЧетных", even, "\nНечетных", odd)

	var code int

	fmt.Print("Введите HTTP-код: ")
	_, errr := fmt.Scan(&code)
	if errr != nil {
		fmt.Println("Ошибка ввода:", errr)
		return
	}

	switch {
	case code < 100 || code > 599:
		fmt.Println("Невалидный HTTP-код")
	case code < 200:
		fmt.Println("1xx — информационный ответ")
	case code < 300:
		fmt.Println("2xx — успех")
	case code < 400:
		fmt.Println("3xx — перенаправление")
	case code < 500:
		fmt.Println("4xx — ошибка клиента")
	default:
		fmt.Println("5xx — ошибка сервера")
	}

}
