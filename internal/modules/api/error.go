package api

import "net/http"

type ErrorInfo struct {
	Status  int
	Message string
}

func RetrieveErrorInfo(err error) *ErrorInfo {
	if err == nil {
		return nil
	}
	return &ErrorInfo{
		Status:  http.StatusInternalServerError,
		Message: err.Error(),
	} // TODO: get error info from error
}
k