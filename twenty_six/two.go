package twentysix

import (
	"fmt"
	"strings"

	"github.com/bmayfi3ld/advent-of-code/pkg/cmd"
	"github.com/bmayfi3ld/advent-of-code/pkg/printing"
	"github.com/bmayfi3ld/advent-of-code/pkg/timer"
	"github.com/bmayfi3ld/advent-of-code/pkg/to"
)

func init() {
	cmd.RegisterCommand("2026-2-1-test", func() error {
		_ = DayTwo(true, "obbvb", to.Ptr(16))
		_ = DayTwo(true, "roygbv", to.Ptr(11))
		_ = DayTwo(true, "vbgyor", to.Ptr(30))
		return DayTwo(true, "vvvvvv", to.Ptr(35))
	})
	cmd.RegisterCommand("2026-2-1", func() error { return DayTwo(true, TWO_INPUT, to.Ptr(3585)) })

	cmd.RegisterCommand("2026-2-2-test", func() error {
		_ = DayTwo(false, "rybryb", to.Ptr(32))
		_ = DayTwo(false, "vrvbvg", to.Ptr(33))
		_ = DayTwo(false, "groovyyoyo", to.Ptr(55))
		return DayTwo(false, "roybgbroygbvroygbv", to.Ptr(103))
	})
	cmd.RegisterCommand("2026-2-2", func() error { return DayTwo(false, TWO_INPUT, to.Ptr(5977)) })

}

func DayTwo(partOne bool, input string, answer *int) error {
	fmt.Println("starting..")
	defer timer.ProfileFunction("DayTwo")()

	dis := 0
	if !partOne {
		newInput := strings.Builder{}
		remainingMap := getMap(input)
		at := 'r'
		for {
			remainingOptions := getRemaining(remainingMap)
			if remainingOptions == "" {
				break
			}
			nextBest := getMaxDistAvail(at, remainingOptions)
			newInput.WriteRune(nextBest)
			at = nextBest
			remainingMap[nextBest]--
		}
		dis = getTotalDist(newInput.String())
	}

	if partOne {
		dis = getTotalDist(input)
	}

	printing.PrintResult(dis, answer)

	return nil
}

func getRemaining(remainMap map[rune]int) string {
	out := strings.Builder{}
	for char, rem := range remainMap {
		if rem > 0 {
			out.WriteRune(char)
		}
	}
	return out.String()
}

func getMap(input string) map[rune]int {
	out := map[rune]int{}

	for _, cur := range input {
		out[cur]++
	}

	return out
}

func getTotalDist(input string) int {
	dis := 0
	previous := 'r'
	for _, cur := range input {
		// disNew = getDist(previous, cur)
		dis += getDist(previous, cur)

		previous = cur
	}
	return dis
}

func getDist(at, going rune) int {
	total := "roygbvroygbv"
	start := 0
	end := 0
	passed := false
	for i, cur := range total {
		if at == cur && passed == false {
			start = i
			passed = true
			continue
		}
		if going == cur && passed == true {
			end = i
			break
		}
	}
	return end - start
}

func getMaxDistAvail(at rune, avail string) rune {
	max := 0
	maxRune := 'X'
	for _, cur := range avail {
		new := getDist(at, cur)
		if new > max {
			max = new
			maxRune = cur
		}
	}
	return maxRune
}

const (
	TWO_INPUT = `ogovovbbvooobbvorgogbgvrovgogvgvrgvggvrgvbrbvvgroooooooovvgrvgvggoboobgggobrvgooogggoogobbvogggobvovoggvgogvrogrogobbboggvogooggogobogvggbvgovoobgvggoooobrrrorovggoorgogggooovooogvbvgrgrgrobovrgvggbbborgvgbvogovvogvvvvogvvrorbgvbvvgbrvrgobvbvvoogvbvvvvrovrggvbvobgovgogovovbbggrrggvvvggggggovgbrgoogbrrgoooorvgvgbgorrogobbobrgvbogovgogrgvgovrovogvovgoorobrovbbgoggvvgorvoorogggooogovrbroogobrovvgggrobrvvoogrvgoogvgoggoobogovvggvvbogbgboooogrogoovogrovgoggogvbovogvooobvggggrobgovrgggovogogggobggbovrobrgovobggvgrvovobgvvbgvrvbvoovogvogobvgrgovogvooggbovobvggvorrgvrgovogrvbgogvvbbrbovrrovgvgbovggrbgrgborgbvovoobovgboogroogrvrgobogrbvoovggoogvoovvovgbovgogobgvvvrbgbgrvgoooovorvvbbrrroobogogvbvgbvooggrgvvggvrvrorbvgvooggrbbrogbovvbgoggovvgobobrbvgvoboggbgogovgoobvvgooooobovoobvgrbgroggorovvgoggogvororvggbrrbbvrvorogoorvrgorbrvrgrgboovvoroorrvrrgogooogvvgbvgogorrggbgogobgboooogrvovbvoooggvvrgobroogovvrgoggvrgoooogroovogrbvgoobggggobgvgovgvovbvgorgobgvrggbgboggooorvvoobobvggbgogorbvvrvovgggrg`
)
