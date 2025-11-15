package commands

import "strings"

// ParseCommand determines the command type from the user input
func ParseCommand(input string) string {
	words := strings.Fields(input)
	if len(words) >= 4 {
		if strings.ToLower(words[1]) == "count(*)" {
			return "query_count"
		}
		return "query_column"
	}
	return input
}

