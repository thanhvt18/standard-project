package authorizer

import (
	"strings"

	"comx.com/golang-base-project/internal/shared/utils/regex"
)

func isInternalPath(url string) bool {
	isMatch, _ := regex.MatchString(url, `/api/v(.*)/internal/(.*)`)
	return isMatch
}

func isCommonPath(url string) bool {
	isMatch, _ := regex.MatchString(url, `/api/v(.*)/common/(.*)`)
	return isMatch
}

func isFilePath(url string) bool {
	isMatch, _ := regex.MatchString(url, `/files/(.*)`)
	return isMatch
}

func isActuatorPath(url string) bool {
	return strings.Contains(url, "actuator")
}
