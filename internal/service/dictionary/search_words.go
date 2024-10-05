package dictionary

import (
	"context"
)

type SearchWordsRequest struct {
	Prefix string `form:"prefix" binding:"required"`
	Limit  int    `form:"limit" binding:"required,min=1,max=50"`
}

type SearchWordsResponse struct {
	Words []string `json:"words"`
}

func (h *Handler) SearchWords(ctx context.Context, req *SearchWordsRequest) (*SearchWordsResponse, error) {
	words, err := h.dictModule.SearchWordsByPrefix(ctx, req.Prefix, req.Limit)
	if err != nil {
		return nil, err
	}

	return &SearchWordsResponse{
		Words: words,
	}, nil
}
