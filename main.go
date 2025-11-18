package main

import (
	"package/ch1"
)

type hello interface {
	greet() string
}

func main() {
	ch1.Switch()
}
