package x

import "fmt"

var privatXGlobal = "ПРИВАТ"

func privatX() {
	fmt.Println("Приватная функция")
}

type privatXstruct struct{}

func (s privatXstruct) privatXmethod() {
	fmt.Println("Я приватный метод :(")
}

func (s privatXstruct) privatXmethod2() {
	fmt.Println("вывожу приватную переменную", privatXGlobal)

	privatStruct := privatXstruct{}
	privatStruct.privatXmethod()
}
