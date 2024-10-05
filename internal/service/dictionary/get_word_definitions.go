package dictionary

import (
	"context"
	"lexinow/internal/dto"
)

type GetWordDefinitionsRequest struct {
	Word string `form:"word" binding:"required"`
}

type GetWordDefinitionsResponse struct {
	WordDefinitions []*dto.WordDefinition `json:"word_definitions"`
}

func (h *Handler) GetWordDefinitions(ctx context.Context, req *GetWordDefinitionsRequest) (*GetWordDefinitionsResponse, error) {
	wordDefinitions, err := h.dictModule.GetWordDefinitions(ctx, req.Word)
	if err != nil {
		return nil, err
	}

	return &GetWordDefinitionsResponse{
		WordDefinitions: wordDefinitions,
	}, nil
}
