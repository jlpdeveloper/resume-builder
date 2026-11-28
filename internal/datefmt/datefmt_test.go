package datefmt

import "testing"

func TestRoleDateRange(t *testing.T) {
	for _, test := range []struct {
		name  string
		start string
		end   string
		want  string
	}{
		{name: "ongoing month", start: "2024-08", want: "August 2024–Present"},
		{name: "year only", start: "2023", end: "2024", want: "2023–2024"},
		{name: "mixed precision", start: "2021-11", end: "2023", want: "November 2021–2023"},
		{name: "month and year", start: "2023", end: "2024-08", want: "2023–August 2024"},
		{name: "full dates", start: "2024-08-03", end: "2024-08-25", want: "August 3, 2024–August 25, 2024"},
		{name: "current end", start: "2024-08", end: "current", want: "August 2024–Present"},
		{name: "malformed dates remain visible", start: "2024-13", end: "2024-08-32", want: "2024-13–2024-08-32"},
		{name: "missing start", end: "2024", want: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := RoleDateRange(test.start, test.end); got != test.want {
				t.Errorf("RoleDateRange(%q, %q) = %q, want %q", test.start, test.end, got, test.want)
			}
		})
	}
}
