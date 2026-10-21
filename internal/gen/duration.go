package gen

import (
	"fmt"
	"strconv"
	"time"
)

func durationBound(text string) (string, error) {
	if duration, err := time.ParseDuration(text); err == nil {
		return strconv.FormatInt(int64(duration), 10), nil
	}
	nanoseconds, err := strconv.ParseInt(text, 0, 64)
	if err != nil {
		return "", fmt.Errorf("invalid duration bound %q", text)
	}
	return strconv.FormatInt(nanoseconds, 10), nil
}

func integerKind(kind string) bool {
	return kind == "int" || kind == "int64" || kind == "uint64" || kind == "time.Duration"
}
