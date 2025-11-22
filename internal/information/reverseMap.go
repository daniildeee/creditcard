package information

import "strings"

func Reverse(line string) string {
	parts := strings.Split(line, ":")
	if len(parts) != 2 {
		return ""
	}
	return parts[1] + ":" + parts[0]
}
