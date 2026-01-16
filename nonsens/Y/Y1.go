package y

import "fmt"

var PublicYYYGlobal = 123

func PublicY() {
	fmt.Println("Первая функция паблик Y")
}

type PublicYStruct struct{}

func (s PublicYStruct) PublicYMethod() {
	fmt.Println("я паблик метод :)")
}
