package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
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
			// rule: Each family must ride in the same bus. (assume each member no more than 4)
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
	reader := bufio.NewReader(os.Stdin)

	// Read number of family
	fmt.Print("Input the number of family: ")
	familyCountStr, _ := reader.ReadString('\n')
	familyCountStr = strings.TrimSpace(familyCountStr)

	familyCount, err := strconv.Atoi(familyCountStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Invalid number of family", familyCountStr)
		os.Exit(1)
	}

	// Read family sizes
	fmt.Print("Input the number of members in the family\n(separated by a space): ")
	membersStr, _ := reader.ReadString('\n')
	membersStr = strings.TrimSpace(membersStr)
	membersParts := strings.Fields(membersStr)

	members := make([]int, 0)
	for _, part := range membersParts {
		num, err := strconv.Atoi(part)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Invalid number of members in family: ", part)
			os.Exit(1)
		}
		members = append(members, num)
	}

	minBuses, err := calculateMinBuses(familyCount, members)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotEqualMemberLength):
			fmt.Fprintln(os.Stderr, "Input must be equal with count of family")
			os.Exit(1)
		default:
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	fmt.Printf("Minimum bus required is: %d\n", minBuses)
}
