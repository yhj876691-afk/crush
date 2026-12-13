package config

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/crush/internal/oauth"
	"github.com/stretchr/testify/require"
)

func TestTokenFields(t *testing.T) {
	t.Parallel()
	fields := tokenFields("openai", &oauth.Token{AccessToken: "at"})
	require.Contains(t, fields, "providers.openai.oauth")
	require.NotContains(t, fields, "providers.openai.api_key")
	fields = tokenFields("hyper", &oauth.Token{AccessToken: "at"})
	require.Contains(t, fields, "providers.hyper.oauth")
	require.Equal(t, "at", fields["providers.hyper.api_key"])
}

func TestTokenAccountIDRoundTrip(t *testing.T) {
	t.Parallel()
	token := &oauth.Token{
		AccessToken: "at", RefreshToken: "rt", IDToken: "idt", AccountID: "acct-42",
		ExpiresIn: 3600, ExpiresAt: 4102444800,
	}
	data, err := json.Marshal(token)
	require.NoError(t, err)
	var restored oauth.Token
	require.NoError(t, json.Unmarshal(data, &restored))
	require.Equal(t, "acct-42", restored.AccountID)
	require.Equal(t, "idt", restored.IDToken)
	require.Equal(t, "rt", restored.RefreshToken)
}

type testResolver struct{}

func (testResolver) ResolveValue(v string) (string, error) {
	if strings.HasPrefix(v, "$") {
		return "", nil
	}
	return v, nil
}

func TestHasAPIKey(t *testing.T) {
	t.Parallel()
	require.False(t, (&ProviderConfig{}).HasAPIKey(testResolver{}))
	require.True(t, (&ProviderConfig{APIKey: "sk-key"}).HasAPIKey(testResolver{}))
	require.False(t, (&ProviderConfig{APIKey: "$OPENAI_API_KEY"}).HasAPIKey(testResolver{}))
}
