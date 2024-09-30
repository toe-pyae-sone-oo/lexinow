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
