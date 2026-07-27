package gerror

import (
	"fmt"
	"net/http"
	"strings"

	"comx.com/golang-base-project/internal/shared/constant"
)

const prefix = constant.PREFIX_ERROR

type GError struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	HttpStatus  int    `json:"http_status"`
	ShouldAlert bool   `json:"should_alert"`
}

func (e GError) Error() string {
	return fmt.Sprintf("status:%d, code: %s, message: %s", e.HttpStatus, e.Code, e.Message)
}

func newCommonGError(code string,
	message string,
	shouldAlert bool) GError {
	return GError{
		genCode(code),
		message,
		http.StatusBadRequest,
		shouldAlert,
	}
}

func newGError(code string,
	message string,
	httpStatus int,
	shouldAlert bool) GError {
	return GError{
		genCode(code),
		message,
		httpStatus,
		shouldAlert,
	}
}

func (e GError) WithParam(param ...any) GError {
	newErr := GError{
		Code:        e.Code,
		Message:     fmt.Sprintf(e.Message, param...),
		HttpStatus:  e.HttpStatus,
		ShouldAlert: e.ShouldAlert,
	}
	return newErr
}

func genCode(code string) string {
	if strings.Contains(code, "GM") {
		return code
	}
	return prefix + code
}
