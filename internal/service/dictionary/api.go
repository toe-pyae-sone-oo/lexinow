package dictionary

import (
	"github.com/gin-gonic/gin"
	"lexinow/internal/modules/api"
	"net/http"
)

func GetWordDefinitions(handler *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := new(GetWordDefinitionsRequest)
		if err := c.ShouldBindQuery(req); err != nil {
			c.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.GetWordDefinitions(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

func SearchWordsByPrefix(handler *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := new(SearchWordsRequest)
		if err := c.ShouldBindQuery(req); err != nil {
			c.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.SearchWordsByPrefix(c, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
