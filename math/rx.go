package math

import (
	"fmt"
	"regexp"
	"strconv"
)

func Match(r *regexp.Regexp, s string, args ...any) bool {
	matches := r.FindStringSubmatch(s)
	if len(matches) == 0 {
		return false
	}
	if len(matches) != len(args)+1 {
		panic(fmt.Sprintf("expected %d submatches got %d", len(args), len(matches)-1))
	}

	for i, v := range args {
		m := matches[i+1]
		switch v := v.(type) {
		case *string:
			*v = m
		case *int:
			var err error
			*v, err = strconv.Atoi(m)
			if err != nil {
				panic(fmt.Sprintf("failed to parse as int %q", m))
			}
		default:
			panic(fmt.Sprintf("unhandled target type %T", v))
		}
	}

	return true
}
