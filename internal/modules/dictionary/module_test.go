package dictionary

import (
	"context"
	"errors"
	"lexinow/internal/dataaccess/db/models"
	"testing"
)

type mockWordDefinitionDM struct {
	definitions []*models.WordDefinition
	err         error
}

func (m *mockWordDefinitionDM) GetByWord(_ context.Context, _ string) ([]*models.WordDefinition, error) {
	return m.definitions, m.err
}

type mockWordPrefixIndexDM struct {
	indexes []*models.WordPrefixIndex
	err     error
}

func (m *mockWordPrefixIndexDM) GetWordsByPrefix(_ context.Context, _ string, _ int) ([]*models.WordPrefixIndex, error) {
	return m.indexes, m.err
}

func TestGetWordDefinitions(t *testing.T) {
	ctx := context.Background()
	dmErr := errors.New("db error")

	tests := []struct {
		name        string
		word        string
		defDM       *mockWordDefinitionDM
		wantErr     error
		wantNil     bool
		wantLen     int
		wantWord    string
		wantTitle   string
		wantSynonym string
	}{
		{
			name:    "empty word returns nil without calling DM",
			word:    "",
			defDM:   &mockWordDefinitionDM{},
			wantNil: true,
		},
		{
			name:    "whitespace-only word returns nil",
			word:    "   ",
			defDM:   &mockWordDefinitionDM{},
			wantNil: true,
		},
		{
			name:    "DM error is propagated",
			word:    "apple",
			defDM:   &mockWordDefinitionDM{err: dmErr},
			wantErr: dmErr,
		},
		{
			name: "returns mapped word definitions",
			word: "apple",
			defDM: &mockWordDefinitionDM{definitions: []*models.WordDefinition{
				{Word: "apple", Title: "Apple (noun)", Definition: "A fruit", Synonyms: []string{"pome"}},
				{Word: "apple", Title: "Apple (verb)", Definition: "To gather apples"},
			}},
			wantLen:     2,
			wantWord:    "apple",
			wantTitle:   "Apple (noun)",
			wantSynonym: "pome",
		},
		{
			name:    "returns empty slice when DM returns no definitions",
			word:    "unknown",
			defDM:   &mockWordDefinitionDM{definitions: []*models.WordDefinition{}},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := New(tt.defDM, &mockWordPrefixIndexDM{})
			result, err := mod.GetWordDefinitions(ctx, tt.word)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantNil {
				if result != nil {
					t.Errorf("expected nil result, got %v", result)
				}
				return
			}
			if len(result) != tt.wantLen {
				t.Fatalf("expected %d definitions, got %d", tt.wantLen, len(result))
			}
			if tt.wantLen > 0 {
				if result[0].Word != tt.wantWord || result[0].Title != tt.wantTitle {
					t.Errorf("unexpected first definition: %+v", result[0])
				}
				if tt.wantSynonym != "" && (len(result[0].Synonyms) == 0 || result[0].Synonyms[0] != tt.wantSynonym) {
					t.Errorf("expected synonym %q, got %v", tt.wantSynonym, result[0].Synonyms)
				}
			}
		})
	}
}

func TestSearchWordsByPrefix(t *testing.T) {
	ctx := context.Background()
	dmErr := errors.New("db error")

	tests := []struct {
		name        string
		prefix      string
		indexes     []*models.WordPrefixIndex
		dmErr       error
		wantErr     error
		wantNil     bool
		wantLen     int
		wantWords   []string
	}{
		{
			name:    "empty prefix returns nil without calling DM",
			prefix:  "",
			wantNil: true,
		},
		{
			name:    "whitespace-only prefix returns nil",
			prefix:  "   ",
			wantNil: true,
		},
		{
			name:    "DM error is propagated",
			prefix:  "app",
			dmErr:   dmErr,
			wantErr: dmErr,
		},
		{
			name:   "deduplicates words",
			prefix: "app",
			indexes: []*models.WordPrefixIndex{
				{Word: "apple"},
				{Word: "application"},
				{Word: "apple"},
			},
			wantLen:   2,
			wantWords: []string{"apple", "application"},
		},
		{
			name:   "preserves order from DM",
			prefix: "app",
			indexes: []*models.WordPrefixIndex{
				{Word: "apple"},
				{Word: "application"},
				{Word: "apply"},
			},
			wantLen:   3,
			wantWords: []string{"apple", "application", "apply"},
		},
		{
			name:    "returns empty slice when DM returns nothing",
			prefix:  "xyz",
			indexes: []*models.WordPrefixIndex{},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := New(&mockWordDefinitionDM{}, &mockWordPrefixIndexDM{indexes: tt.indexes, err: tt.dmErr})
			result, err := mod.SearchWordsByPrefix(ctx, tt.prefix, 10)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantNil {
				if result != nil {
					t.Errorf("expected nil result, got %v", result)
				}
				return
			}
			if len(result) != tt.wantLen {
				t.Fatalf("expected %d words, got %d: %v", tt.wantLen, len(result), result)
			}
			for i, w := range tt.wantWords {
				if result[i] != w {
					t.Errorf("expected result[%d] = %q, got %q", i, w, result[i])
				}
			}
		})
	}
}
