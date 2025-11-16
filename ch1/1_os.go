package ch1

import "os"

func Handle() string {
	var s, sep string
	s = "Arguments:"

	for i := 1; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}

	return s
}
