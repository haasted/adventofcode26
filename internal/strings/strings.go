package strings

import (
	"strings"

	"github.com/samber/lo"
)

// Split single string into lines and remove empty ones
// Meant for sanitizing test data
func StringToLines(in string) (out []string) {
	out = strings.Split(in, "\n")
	out = lo.Filter(out, func(s string, _ int) bool {
		// Remove any emptry strings - Artifacts of copy-paste and test data
		return len(strings.TrimSpace(s)) > 0
	})

	return
}
