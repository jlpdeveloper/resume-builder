package datefmt

import (
	"strings"
	"time"
)

// RoleDateRange formats role dates without changing their source values.
func RoleDateRange(start, end string) string {
	if start == "" {
		return ""
	}
	if end == "" || strings.EqualFold(end, "present") || strings.EqualFold(end, "current") {
		end = "Present"
	} else {
		end = format(end)
	}
	return format(start) + "–" + end
}

func format(value string) string {
	for _, layout := range []struct {
		input  string
		output string
	}{
		{input: "2006", output: "2006"},
		{input: "2006-01", output: "January 2006"},
		{input: "2006-01-02", output: "January 2, 2006"},
	} {
		date, err := time.Parse(layout.input, value)
		if err == nil && date.Format(layout.input) == value {
			return date.Format(layout.output)
		}
	}
	return value
}
