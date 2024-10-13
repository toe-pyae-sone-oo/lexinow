package api

import (
	"errors"
	"lexinow/internal/errz"
	"net/http"
)

type ErrorInfo struct {
	Status  int
	Message string
	Fields  map[string]string
}

func RetrieveErrorInfo(err error) *ErrorInfo {
	if err == nil {
		return nil
	}

	var errZ *errz.Error
	if errors.As(err, &errZ) {
		return &ErrorInfo{
			Status:  code2Status(errZ.Code()),
			Message: errZ.Message(),
			Fields:  errZ.Fields(),
		}
	}

	return &ErrorInfo{
		Status:  http.StatusInternalServerError,
		Message: err.Error(),
		Fields:  errZ.Fields(),
	}
}
