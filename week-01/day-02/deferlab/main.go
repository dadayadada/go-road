package main

import (
	"fmt"
	"time"
)

func case1() {
	x := 10
	defer fmt.Println("case1:", x) // 10
	x = 42
}

func case2() {
	x := 10
	defer func() {
		fmt.Println("case2:", x) // тут будет точно 42
	}()
	x = 42
}
func case3() (res int) { // 15
	defer func() {
		res += 10
	}()
	return 5
}
func case4() int {
	res := 5
	defer func() { // 5
		res += 10
	}()
	return res
}

func measure(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took %v\n", name, time.Since(start))
	}
}
func slowWork() {
	defer measure("slowWork")()
	time.Sleep(50 * time.Millisecond) // первые вызывают measure сразу при входе (фиксируют start), вторые откладывают вызов возвращённой функции на выход.
}

func main() {

	case1()
	case2()
	fmt.Println("case3:", case3())
	fmt.Println("case4:", case4())

	for i := 1; i <= 3; i++ {
		defer fmt.Println(i)

	}

	slowWork()

}
