package dictionary

import (
	"github.com/gin-gonic/gin"
	"lexinow/internal/modules/api"
	"net/http"
)

func GetWordDefinitions(handler *Handler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		req := new(GetWordDefinitionsRequest)
		if err := ctx.ShouldBindQuery(req); err != nil {
			ctx.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.GetWordDefinitions(ctx, req)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

func SearchWords(handler *Handler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		req := new(SearchWordsRequest)
		if err := ctx.ShouldBindQuery(req); err != nil {
			ctx.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		resp, err := handler.SearchWords(ctx, req)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, api.Response{
				Message: err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}
