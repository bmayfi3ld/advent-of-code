package printing

import "fmt"

func PrintResult(got int, wanted *int) {
	if wanted == nil {
		fmt.Println("no answer supplied, skipping check")

		return
	}

	if got == *wanted {
		fmt.Print("correct! ")
	} else {
		fmt.Print("wrong! ")
	}

	fmt.Printf("got %d wanted %d\n", got, *wanted)
}
