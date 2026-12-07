package internal

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var infiniteAliases = map[string]bool{
	"0": true, "inf": true, "infinite": true, "forever": true, "∞": true,
}

func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if infiniteAliases[s] {
		return 0, nil
	}

	var total time.Duration
	i := 0
	for i < len(s) {
		start := i
		for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
			i++
		}
		if start == i {
			return 0, fmt.Errorf("expected number at position %d", start)
		}
		num, err := strconv.ParseFloat(s[start:i], 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number %q", s[start:i])
		}
		unitStart := i
		for i < len(s) && !(s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
			i++
		}
		unit := s[unitStart:i]
		var d time.Duration
		switch unit {
		case "d":
			d = time.Duration(num * 24 * float64(time.Hour))
		case "h":
			d = time.Duration(num * float64(time.Hour))
		case "m":
			d = time.Duration(num * float64(time.Minute))
		case "s":
			d = time.Duration(num * float64(time.Second))
		default:
			return 0, fmt.Errorf("unknown unit %q (supported: d, h, m, s)", unit)
		}
		total += d
	}
	return total, nil
}

func FormatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int64(d.Seconds())
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60)
}
