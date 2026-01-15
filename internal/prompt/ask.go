package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Ask(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	return input
}
