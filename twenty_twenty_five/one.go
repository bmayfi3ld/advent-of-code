package twentytwentyfive

import (
	"fmt"

	"strconv"
	"strings"

	"github.com/bmayfi3ld/advent-of-code/pkg/cmd"
	"github.com/bmayfi3ld/advent-of-code/pkg/printing"
	wrapper "github.com/bmayfi3ld/advent-of-code/pkg/timer"
	"github.com/bmayfi3ld/advent-of-code/pkg/to"
)

func init() {
	cmd.RegisterCommand("2025-1-1-test", func() error { return DayOne(true, ONE_TEST_INPUT, to.Ptr(3)) })
	cmd.RegisterCommand("2025-1-1", func() error { return DayOne(true, ONE_INPUT, to.Ptr(962)) })
	cmd.RegisterCommand("2025-1-2-test", func() error { return DayOne(false, ONE_TEST_INPUT, to.Ptr(6)) })
	cmd.RegisterCommand("2025-1-2", func() error { return DayOne(false, ONE_INPUT, nil) })
}

func DayOne(partOne bool, input string, answer *int) error {
	fmt.Println("starting..")
	defer wrapper.ProfileFunction("DayOnePartOne")()

	clicksAtZero := 0

	startPosition := 50

	commands := strings.Split(strings.TrimSpace(input), "\n")

	for _, command := range commands {
		numForCommand, err := getAmount(command)
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		multiplier := 1
		if command[0] == 'L' {
			multiplier = -1
		}

		extraZeroes := 0
		startPosition, extraZeroes = updatePosition(multiplier*numForCommand, startPosition)

		if partOne && startPosition == 0 {
			clicksAtZero++
		}

		if !partOne {
			clicksAtZero += extraZeroes
		}

	}

	// 6279 too high
	// 5695 too low
	// 5707 wrong
	// 5765
	printing.PrintResult(clicksAtZero, answer)

	return nil
}

func getAmount(input string) (int, error) {
	numberPortion := input[1:]
	num, err := strconv.Atoi(numberPortion)
	if err != nil {
		return 0, fmt.Errorf("conver answer to num: %w", err)
	}

	return num, nil
}

// update current starting with amount and return new position
// also returns how many times the dial passed zero in the process
func updatePosition(amount, startingPoint int) (int, int) {
	new := startingPoint + amount
	zeros := 0

	for {
		if new < 0 {
			new += 100
			zeros++
		} else if new >= 100 {
			new -= 100
			zeros++
		} else {
			break
		}
	}

	// then just get the final position separate
	new = (startingPoint + amount) % 100

	if new < 0 {
		new = 100 + new
	}

	// fmt.Printf("started at %02d, moved %04d, ended at %02d, passed zero %d\n", startingPoint, amount, new, zeros)

	return new, zeros
}
