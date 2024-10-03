package dictionary

import (
	"github.com/gin-gonic/gin"
	"lexinow/internal/modules/api"
	"net/http"
)

func GetWordDefinitions(handler *Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		word := c.Query("word")
		resp, err := handler.GetWordDefinitions(c, &GetWordDefinitionsRequest{
			Word: word,
		})
		if err != nil {
			api.HandleError(c, err)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

func SearchWords(handler *Handler) gin.HandlerFunc {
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
