package main

import "fmt"

func main(){
	var a int
	fmt.Printf("%T = %#v\n", a,a)
	var b int64
	fmt.Printf("%T = %#v\n", b ,b)
	var c float64
	fmt.Printf("%T = %#v\n", c ,c)
	var d bool
	fmt.Printf("%T = %#v\n", d,d)
	var e string
	fmt.Printf("%T = %#v\n", e,e)
	
	aa := 12
	fmt.Printf("\n%T = %#v\n", aa,aa)
	bb := 20000000000
	fmt.Printf("%T = %#v\n", bb,bb)
	cc := 0.123127
	fmt.Printf("%T = %#v\n", cc,cc)
	dd := true
	fmt.Printf("%T = %#v\n", dd,dd)
	ee := "Hey"
	fmt.Printf("%T = %#v\n", ee,ee)

	var priv int32 = 42
	otiv := int64(priv)
	fmt.Printf("\n%T = %#v\n", otiv,otiv)

	var overflow1 int32 = 2_000_000_000
	var overflow2 int32 = 2_000_666_000
	fmt.Println(overflow1 + overflow2) // получилось отрицательное число значит все правильно!

	var overflow3 int64 = 5_000_000_000_000_000_000
	var overflow4 int64 = 5_000_666_000_000_666_000
	fmt.Println(overflow3 + overflow4) // так же успешно

}