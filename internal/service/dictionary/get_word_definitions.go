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
