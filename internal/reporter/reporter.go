package reporter

import (
	"fmt"
	"go-project-1/internal/analyzer" // or your module name
)

func PrintStats(s analyzer.Stats) {
	fmt.Printf("Total lines: %d\nError lines: %d\nEmpty lines: %d\n", s.Total, s.Errors, s.Empty)
}
