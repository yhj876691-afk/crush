package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProviderLoadIgnoresLegacyAccountState(t *testing.T) {
	workDir, _ := isolateLoadEnv(t)
	path := filepath.Join(workDir, "crush.json")
	data := []byte(`{"providers":{
		"local":{"base_url":"http://localhost:11434/v1","api_key":"mirrored",
			"oauth":{"access_token":"mirrored","refresh_token":"unused"},
			"auth":{"token_url":"https://example.invalid/oauth"},"models":[{"id":"local-model"}]},
		"other":{"base_url":"https://example.invalid/v1","api_key":"configured-key",
			"oauth":{"access_token":"old"},"models":[{"id":"other-model"}]}
	}}`)
	require.NoError(t, os.WriteFile(path, data, 0o600))
	store := loadIsolated(t, workDir)
	for range 2 {
		require.Len(t, store.KnownProviders(), 2)
		for id, want := range map[string]string{"local": "", "other": "configured-key"} {
			p, ok := store.Config().Providers.Get(id)
			require.True(t, ok)
			require.Nil(t, p.OAuthToken)
			require.Nil(t, p.Auth)
			require.Equal(t, want, p.APIKey)
			require.Equal(t, want, p.APIKeyTemplate)
			require.False(t, p.NeedsSignIn())
			require.False(t, p.UsesOAuth())
		}
		require.NoError(t, store.ReloadFromDisk(t.Context()))
	}
	original, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, data, original)
}
