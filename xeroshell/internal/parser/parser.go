package parser

import "strings"

func Parse(text string) (string, []string) {
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return "", nil
	}
	command := parts[0]
	args := parts[1:]
	return command, args
}
