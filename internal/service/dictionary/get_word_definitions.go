package dictionary

import (
	"context"
	"lexinow/internal/dto"
	"lexinow/internal/modules/api"
	"net/http"
)

type GetWordDefinitionsRequest struct {
	Word string
}

func (r *GetWordDefinitionsRequest) Validate() error {
	if r.Word == "" {
		return api.NewError(http.StatusBadRequest, "word cannot be empty")
	}
	return nil
}

type GetWordDefinitionsResponse struct {
	WordDefinitions []*dto.WordDefinition `json:"word_definitions"`
}

func (h *Handler) GetWordDefinitions(ctx context.Context, req *GetWordDefinitionsRequest) (*GetWordDefinitionsResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	wordDefinitions, err := h.dictModule.GetWordDefinitions(ctx, req.Word)
	if err != nil {
		return nil, err
	}

	return &GetWordDefinitionsResponse{
		WordDefinitions: wordDefinitions,
	}, nil
}

type SearchWordsRequest struct {
	Prefix string `form:"prefix" binding:"required"`
	Limit  int    `form:"limit" binding:"required,min=1,max=50"`
}

type SearchWordsResponse struct {
	Words []string `json:"words"`
}

func (h *Handler) SearchWordsByPrefix(ctx context.Context, req *SearchWordsRequest) (*SearchWordsResponse, error) {
	words, err := h.dictModule.SearchWordsByPrefix(ctx, req.Prefix, req.Limit)
	if err != nil {
		return nil, err
	}

	return &SearchWordsResponse{
		Words: words,
	}, nil
}
