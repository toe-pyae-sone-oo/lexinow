package dictionary

import (
	"context"
	"github.com/gin-gonic/gin"
	"lexinow/internal/modules/api"
	"net/http"
)

//go:generate gowrap gen -p lexinow/internal/service/dictionary -i handler -t ../../../resources/templates/dictionary/api.gen.go.tmpl -o api_gen.go -g
type handler interface {
	GetWordDefinitions(ctx context.Context, req *GetWordDefinitionsRequest) (*GetWordDefinitionsResponse, error)
	SearchWords(ctx context.Context, req *SearchWordsRequest) (*SearchWordsResponse, error)
}

func GetWordDefinitions(handler handler) gin.HandlerFunc {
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

func SearchWords(handler handler) gin.HandlerFunc {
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
