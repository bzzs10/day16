package greeting

import "fmt"

func SayHello() {
	fmt.Println("hello package golang!")

	j := GiveMeInt()

	fmt.Println(j)
}
