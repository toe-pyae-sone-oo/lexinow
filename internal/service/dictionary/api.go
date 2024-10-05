package dictionary

import (
	"context"
)

//go:generate gowrap gen -p lexinow/internal/service/dictionary -i handler -t ../../../resources/templates/dictionary/api.gen.go.tmpl -o api_gen.go -g
type handler interface {
	GetWordDefinitions(ctx context.Context, req *GetWordDefinitionsRequest) (*GetWordDefinitionsResponse, error)
	SearchWords(ctx context.Context, req *SearchWordsRequest) (*SearchWordsResponse, error)
}
