package dto

import "lexinow/internal/dataaccess/db/models"

type WordDefinition struct {
	Word       string   `json:"word"`
	Title      string   `json:"title"`
	Definition string   `json:"definition"`
	Synonyms   []string `json:"synonyms"`
}

func NewWordDefinitionFromModel(model *models.WordDefinition) *WordDefinition {
	return &WordDefinition{
		Word:       model.Word,
		Title:      model.Title,
		Definition: model.Definition,
		Synonyms:   model.Synonyms,
	}
}
