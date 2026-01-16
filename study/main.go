package main

import (
	"fmt"
	"study/user"

	"github.com/k0kubun/pp"
)

func main() {
	// u := user.User("Ярик", 12)
	u := user.User{Name: "Марина", Age: 16}
	fmt.Println("user", u)
	pp.Println(u)

	// fmt.Println("hello world!")

	// greeting.SayHello()[]

	// greeting.SayBad()

	// i := greeting.GiveMeInt()
	// fmt.Println("i:", i)
}
