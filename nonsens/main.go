package main

import (
	"fmt"
	x "mead/X"
)

func main() {
	x.PublicX()
	fmt.Println("var:", x.PublicXGlobal)

	s := x.PublicXStruct{}
	s.PublicXMethod()

	s.PrivatXmethod2()
}
