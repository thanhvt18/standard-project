package gerror

import (
	"net/http"

	"comx.com/golang-base-project/internal/shared/constant"
)

var (
	Nil                = newGError("200", "success", http.StatusOK, false)
	UNKNOWN            = newGError(constant.INTERNAL_SERVER_ERROR_CODE, constant.INTERNAL_SERVER_ERROR_MESSAGE, http.StatusInternalServerError, false)
	ErrAccessDenied    = newGError("GM0666", "access denied", http.StatusUnauthorized, false)
	ErrBadRequest      = newGError("GM0400", "%s", http.StatusBadRequest, false)
	ErrAccountNotFound = newCommonGError("001", "account not found", false)
)
