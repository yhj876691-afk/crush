// Package hyper decodes Prism metadata from legacy Hyper conversations.
package hyper

import (
	"encoding/json"
	"net/http"
	"strconv"

	"charm.land/fantasy/providers/openai"
)

const (
	Name        = "hyper"
	DisplayName = "Charm Hyper"

	PrismModelIDHeader         = "X-Prism-Model-Id"
	PrismModelNameHeader       = "X-Prism-Model-Name"
	PrismModelEffortIDHeader   = "X-Prism-Model-Effort-Id"
	PrismModelEffortNameHeader = "X-Prism-Model-Effort-Name"

	PrismModelIDField         = "x-prism-model-id"
	PrismModelNameField       = "x-prism-model-name"
	PrismModelEffortIDField   = "x-prism-model-effort-id"
	PrismModelEffortNameField = "x-prism-model-effort-name"
)

// HeaderFunc translates legacy Prism response headers to metadata fields.
func HeaderFunc(header http.Header, metadata *openai.ProviderMetadata) {
	copyHeaderField(header, metadata, PrismModelIDHeader, PrismModelIDField)
	copyHeaderField(header, metadata, PrismModelNameHeader, PrismModelNameField)
	copyHeaderField(header, metadata, PrismModelEffortIDHeader, PrismModelEffortIDField)
	copyHeaderField(header, metadata, PrismModelEffortNameHeader, PrismModelEffortNameField)
}

func copyHeaderField(header http.Header, metadata *openai.ProviderMetadata, headerName, fieldName string) {
	value := header.Get(headerName)
	if value == "" {
		return
	}
	if metadata.ExtraFields == nil {
		metadata.ExtraFields = make(map[string]json.RawMessage)
	}
	metadata.ExtraFields[fieldName] = json.RawMessage(strconv.Quote(value))
}
