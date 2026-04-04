package service

import (
	"context"
	"errors"
	"testing"
)

func TestHandler_SearchWords(t *testing.T) {
	ctx := context.Background()
	modErr := errors.New("module error")

	tests := []struct {
		name      string
		dictMock  *mockDictModule
		req       *SearchWordsRequest
		wantErr   error
		wantWords []string
	}{
		{
			name:     "module error is propagated",
			dictMock: &mockDictModule{err: modErr},
			req:      &SearchWordsRequest{Prefix: "app", Limit: 10},
			wantErr:  modErr,
		},
		{
			name:      "returns words response",
			dictMock:  &mockDictModule{words: []string{"apple", "application", "apply"}},
			req:       &SearchWordsRequest{Prefix: "app", Limit: 10},
			wantWords: []string{"apple", "application", "apply"},
		},
		{
			name:      "returns empty words response",
			dictMock:  &mockDictModule{words: []string{}},
			req:       &SearchWordsRequest{Prefix: "xyz", Limit: 10},
			wantWords: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(tt.dictMock, &mockAccountModule{})
			resp, err := h.SearchWords(ctx, tt.req)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(resp.Words) != len(tt.wantWords) {
				t.Fatalf("expected %d words, got %d: %v", len(tt.wantWords), len(resp.Words), resp.Words)
			}
			for i, w := range tt.wantWords {
				if resp.Words[i] != w {
					t.Errorf("expected words[%d] = %q, got %q", i, w, resp.Words[i])
				}
			}
		})
	}
}
