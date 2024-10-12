package api

import (
	"lexinow/internal/errz"
	"net/http"
)

var errCodeToStatusMap = map[errz.Code]int{
	errz.SYSTEM: http.StatusInternalServerError,
	errz.PARAM:  http.StatusBadRequest,
}

func code2Status(code errz.Code) int {
	status, ok := errCodeToStatusMap[code]
	if !ok {
		return http.StatusInternalServerError
	}

	return status
}
