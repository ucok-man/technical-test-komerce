package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/ucok-man/test-komerce/internal/prompt"
)

var (
	ErrNotEqualMemberLength = errors.New("family count not equal with member length")
	ErrOverflowMemberSize   = errors.New("each member in family must be equal or less than 4")
)

func calculateMinBuses(familyCount int, members []int) (int, error) {
	if familyCount != len(members) {
		return 0, ErrNotEqualMemberLength
	}

	// asc sort in place
	sort.Ints(members)

	left, right := 0, len(members)-1
	buses := 0

	for left <= right {

		switch {
		case members[left]+members[right] <= 4:
			left++
			right--

		default:
			// because rule: Each minibus can carry a maximum of 4 passengers.
			// rule: Each family must ride in the same bus. (assume each member in family no more than 4)
			if members[right] > 4 {
				return 0, ErrOverflowMemberSize
			} else {
				right--
			}
		}
		buses++
	}

	return buses, nil
}

func main() {
	familyCountStr := prompt.Ask("Input the number of family: ")
	familyCount, err := strconv.Atoi(familyCountStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "err: Invalid number of family", familyCountStr)
		os.Exit(1)
	}

	memberStr := prompt.Ask("Input members in the family (separated by a space): ")
	membersParts := strings.Fields(memberStr)
	members := make([]int, 0)
	for _, part := range membersParts {
		num, err := strconv.Atoi(part)
		if err != nil {
			fmt.Fprintln(os.Stderr, "err: Invalid number of members in family: ", part)
			os.Exit(1)
		}
		members = append(members, num)
	}

	minBuses, err := calculateMinBuses(familyCount, members)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotEqualMemberLength):
			fmt.Fprintln(os.Stderr, "err: Input must be equal with count of family")
			os.Exit(1)
		default:
			fmt.Fprintln(os.Stderr, "err: ", err)
			os.Exit(1)
		}
	}

	fmt.Printf("Minimum bus required is: %d\n", minBuses)
}
