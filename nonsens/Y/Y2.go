package y

import "fmt"

var privatYGlobal = "ПРИВАТ Y"

func privatY() {
	fmt.Println("Приватная функция")
}

type privatYstruct struct{}

func (s privatYstruct) privatYmethod() {
	fmt.Println("Я приватный метод Y :(")
}
