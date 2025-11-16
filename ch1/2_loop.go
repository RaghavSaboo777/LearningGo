package ch1

import "os"

func Loop() string {
	var s, sep string
	s = "Arguments:"

	//Infinite Loop
	// for{

	// }

	for _, i := range os.Args {
		s += sep + i
		sep = " "
	}

	for i := 1; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}

	return s
}
