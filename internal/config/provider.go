package config

import (
	"encoding/json"

	"charm.land/catwalk/v3/pkg/catwalk"
)

// Model defines the fields supported by local configuration and the API.
// Keep the SDK representation internal to the agent and model selection.
type Model struct {
	ID               string               `json:"id" jsonschema:"required,description=Model identifier used by the provider API"`
	Type             catwalk.Type         `json:"type,omitempty"`
	Name             string               `json:"name,omitempty"`
	ContextWindow    int64                `json:"context_window,omitempty"`
	DefaultMaxTokens int64                `json:"default_max_tokens,omitempty"`
	Reasoning        catwalk.Reasoning    `json:"reasoning,omitzero"`
	Capabilities     catwalk.Capabilities `json:"capabilities,omitzero"`
	MaxAttachments   int                  `json:"max_attachments,omitempty"`
	Options          catwalk.ModelOptions `json:"options,omitzero"`
}

// ModelFromCatwalk returns the public model description.
func ModelFromCatwalk(m catwalk.Model) Model {
	return Model{
		ID: m.ID, Type: m.Type, Name: m.Name,
		ContextWindow: m.ContextWindow, DefaultMaxTokens: m.DefaultMaxTokens,
		Reasoning: m.Reasoning, Capabilities: m.Capabilities,
		MaxAttachments: m.MaxAttachments, Options: m.Options,
	}
}

// Catwalk converts the public model description for internal use.
func (m Model) Catwalk() catwalk.Model {
	return catwalk.Model{
		ID: m.ID, Type: m.Type, Name: m.Name,
		ContextWindow: m.ContextWindow, DefaultMaxTokens: m.DefaultMaxTokens,
		Reasoning: m.Reasoning, Capabilities: m.Capabilities,
		MaxAttachments: m.MaxAttachments, Options: m.Options,
	}
}

type modelList []catwalk.Model

func (modelList) JSONSchemaAlias() any { return []Model{} }

func (models *modelList) UnmarshalJSON(data []byte) error {
	var entries []Model
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	*models = make(modelList, len(entries))
	for i := range entries {
		(*models)[i] = entries[i].Catwalk()
	}
	return nil
}

func (models modelList) MarshalJSON() ([]byte, error) {
	entries := make([]Model, len(models))
	for i := range models {
		entries[i] = ModelFromCatwalk(models[i])
	}
	return json.Marshal(entries)
}

// Providers exposes the locally configured provider list to callers using the
// original interface. There is no shared catalog, cache or network lookup.
func Providers(cfg *Config) ([]catwalk.Provider, error) {
	return cfg.ConfiguredProviders(), nil
}
