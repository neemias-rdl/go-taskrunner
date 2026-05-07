package helpers

import (
	"fmt"
	"time"
)

type Stats struct {
	StartTime time.Time
}

func (s Stats) getElapsedTime() time.Duration {
	return time.Since(s.StartTime)
}

func (s Stats) FormatStats() string {
	elapsedTime := s.getElapsedTime()

	formatted := fmt.Sprintf(`
		*---*---*---*
		> Elapsed Time: %s
		*---*---*---*
	`, elapsedTime)
	return formatted
}
