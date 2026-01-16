package x

import "fmt"

var PublicXGlobal = 100

func PublicX() {
	fmt.Println("Первая функция паблик X")
}

type PublicXStruct struct{}

func (s PublicXStruct) PublicXMethod() {
	fmt.Println("я паблик метод :)")
}

func (s PublicXStruct) PrivatXmethod2() {
	fmt.Println("вывожу приватную переменную", privatXGlobal)
	privatX()

	privatStruct := privatXstruct{}
	privatStruct.privatXmethod()
}
