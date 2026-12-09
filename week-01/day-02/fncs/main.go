package main

import (
	"errors"
	"fmt"
	"strconv"
)

func SafeDiv(a, b int64) (int64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}

	return a / b, nil

}
func SplitMoney(kopecks int64) (rub int64, kop int64) {

	return kopecks / 100, kopecks % 100
}

func ParsePositiveInt(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	} else if n <= 0 {
		return 0, errors.New("number must be > 0")
	}

	return strconv.ParseInt(s, 10, 64)
}
func main() {

	var a int64 = 10
	var b int64 = 0
	fmt.Println(SafeDiv(a, b))

	fmt.Println(SplitMoney(-1001))
	fmt.Println(ParsePositiveInt("12"))
}
