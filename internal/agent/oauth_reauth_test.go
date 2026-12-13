package agent

import (
	"testing"

	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/oauth"
	"github.com/stretchr/testify/require"
)

func TestProviderRefreshUsesOnlyConfiguredCredentials(t *testing.T) {
	t.Parallel()
	c := &coordinator{}
	p := config.ProviderConfig{ID: "local", OAuthToken: &oauth.Token{AccessToken: "legacy"}}
	require.Nil(t, c.makeAuthRefreshCallback(p))
	p.AWSAuthRefresh = "aws sso login"
	require.Nil(t, c.makeAuthRefreshCallback(p))
	p.ID = "bedrock"
	require.NotNil(t, c.makeAuthRefreshCallback(p))
	p = config.ProviderConfig{ID: "local", APIKeyTemplate: "$MODEL_API_KEY"}
	require.NotNil(t, c.makeAuthRefreshCallback(p))
}

func TestProviderAuthFailureMessageNamesProviderAndConfigFiles(t *testing.T) {
	t.Parallel()
	m := Model{ModelCfg: config.SelectedModel{Provider: "copilot"}, ProviderName: "GitHub Copilot"}
	require.Equal(t, "Authentication failed for GitHub Copilot. Check the API key in crush.json or crushrc.", providerAuthFailureMessage(m))
	m.ProviderName = ""
	require.Contains(t, providerAuthFailureMessage(m), "Authentication failed for copilot")
}
