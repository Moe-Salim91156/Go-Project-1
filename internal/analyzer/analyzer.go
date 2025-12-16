package analyzer

import "strings"

type Stats struct {
	Total  int
	Errors int
	Empty  int
}

func AnalyzeLines(lines []string) Stats {
	var s Stats
	for _, line := range lines {
		s.Total++
		if strings.Contains(line, "ERROR") {
			s.Errors++
		} else if len(strings.TrimSpace(line)) == 0 {
			s.Empty++
		}
	}
	return s
}
