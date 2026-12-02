package timer

import (
	"fmt"
	"time"
)

var TotalTime  time.Duration

// usage: 	defer ProfileFunction("exampleFunction")()
func ProfileFunction(name string) func() {
	start := time.Now()
	return func() {
		elapsed := time.Since(start)
		TotalTime += elapsed
		fmt.Printf("%s execution time: %s\n", name, elapsed)
	}
}
