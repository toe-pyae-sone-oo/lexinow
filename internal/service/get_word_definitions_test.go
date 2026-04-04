package service

import (
	"context"
	"errors"
	"lexinow/internal/dto"
	"testing"
)

func TestHandler_GetWordDefinitions(t *testing.T) {
	ctx := context.Background()
	modErr := errors.New("module error")

	tests := []struct {
		name        string
		dictMock    *mockDictModule
		req         *GetWordDefinitionsRequest
		wantErr     error
		wantLen     int
		wantWord    string
		wantTitle   string
	}{
		{
			name:     "module error is propagated",
			dictMock: &mockDictModule{err: modErr},
			req:      &GetWordDefinitionsRequest{Word: "apple"},
			wantErr:  modErr,
		},
		{
			name: "returns word definitions response",
			dictMock: &mockDictModule{definitions: []*dto.WordDefinition{
				{Word: "apple", Title: "Apple (noun)", Definition: "A fruit", Synonyms: []string{"pome"}},
			}},
			req:       &GetWordDefinitionsRequest{Word: "apple"},
			wantLen:   1,
			wantWord:  "apple",
			wantTitle: "Apple (noun)",
		},
		{
			name:     "returns empty definitions response",
			dictMock: &mockDictModule{definitions: []*dto.WordDefinition{}},
			req:      &GetWordDefinitionsRequest{Word: "unknown"},
			wantLen:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(tt.dictMock, &mockAccountModule{})
			resp, err := h.GetWordDefinitions(ctx, tt.req)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(resp.WordDefinitions) != tt.wantLen {
				t.Fatalf("expected %d definitions, got %d", tt.wantLen, len(resp.WordDefinitions))
			}
			if tt.wantLen > 0 {
				if resp.WordDefinitions[0].Word != tt.wantWord || resp.WordDefinitions[0].Title != tt.wantTitle {
					t.Errorf("unexpected definition: %+v", resp.WordDefinitions[0])
				}
			}
		})
	}
}
