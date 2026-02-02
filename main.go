package main

import (
	"fmt"
	"strings"
)

func main() {

	x := "#"
	y := " "

	var size1 int

	var size2 int

	fmt.Println("Введите размер по вертикали:")
	fmt.Scan(&size1)

	fmt.Println("Введите размер по горизонтали:")
	fmt.Scan(&size2)
	
	for a := 0; a != size2; a++{
		
		itog := x + y
	
		if a % 2 == 0 {
			fmt.Println("",strings.Repeat(itog, size1) )
		}else {
			fmt.Println(strings.Repeat(itog, size1) )

		}

		
	}
}