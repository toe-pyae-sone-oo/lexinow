package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

const (
	defaultErrorMessage = "Something went wrong. Please try again later."
)

type Error struct {
	Code    int
	Message string
}

func NewError(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("code: %d, message: %s", e.Code, e.Message)
}

func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	var apiErr *Error
	if ok := errors.As(err, &apiErr); !ok {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, Response{
			Message: defaultErrorMessage,
		})
		return
	}

	c.JSON(apiErr.Code, Response{
		Message: apiErr.Message,
	})
}
