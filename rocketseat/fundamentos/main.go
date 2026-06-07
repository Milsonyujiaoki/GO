package main

import (
	"fmt"
	"fundamentos/highOrder"
	"fundamentos/commonfunc"

)

func main(){
	fmt.Println("hello world!")
	fmt.Println(highorder.Somar(2)(3))
	fmt.Println(commonfunc.Somar_1(2, 3))
	x, y := commonfunc.Dividir(10, 3)
	fmt.Println("A divisão é", x, "e o resto é", y)
}
