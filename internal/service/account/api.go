package account

import (
	"github.com/gin-gonic/gin"
	"lexinow/internal/modules/api"
	"net/http"
)

func CreateAccount(handler *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := new(CreateAccountRequest)
		if err := c.ShouldBindBodyWithJSON(req); err != nil {
			c.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.CreateAccount(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

func GetAccount(handler *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := new(GetAccountRequest)
		if err := c.ShouldBindUri(req); err != nil {
			c.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.GetAccount(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
