package main

import (
	"fmt"
	"package/ch1"
)

type hello interface {
	greet() string
}

func main() {

	fmt.Println(ch1.Handle())
}
