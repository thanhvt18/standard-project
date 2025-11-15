package regex

import (
	"regexp"
)

func MatchString(str string, pattern string) (bool, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false, err
	}

	return re.MatchString(str), nil
}
