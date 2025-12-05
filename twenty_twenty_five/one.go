package twentytwentyfive

import (
	"fmt"

	"github.com/bmayfi3ld/advent-of-code/pkg/cmd"
	"github.com/bmayfi3ld/advent-of-code/pkg/printing"
	wrapper "github.com/bmayfi3ld/advent-of-code/pkg/timer"
	"github.com/bmayfi3ld/advent-of-code/pkg/to"
)

func init() {
	cmd.RegisterCommand("2025-1-1-test", func() error { return DayOnePartOne(ONE_ONE_TEST_INPUT, to.Ptr(3)) })
	cmd.RegisterCommand("2025-1-1", func() error { return DayOnePartOne(ONE_INPUT, to.Ptr(962)) })
	// cmd.RegisterCommand("2025-1-2-test", func() error { return DayOnePartTwo(ONE_TWO_TEST_INPUT) })
	// cmd.RegisterCommand("2025-1-2", func() error { return DayOnePartTwo(ONE_INPUT) })
}

func DayOnePartOne(input string, answer *int) error {
	fmt.Println("starting..")
	defer wrapper.ProfileFunction("DayOnePartOne")()

	clicksAtZero := 0
	
	

	printing.PrintResult(clicksAtZero, answer)

	return nil
}
