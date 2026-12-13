package config

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/charmbracelet/crush/internal/oauth"
	"github.com/stretchr/testify/require"
)

func TestProviderIgnoresSubscriptionModels(t *testing.T) {
	t.Parallel()
	api := []catwalk.Model{{ID: "configured"}}
	cached := []catwalk.Model{{ID: "cached"}}
	for _, id := range []string{"openai", "xai", "copilot"} {
		t.Run(id, func(t *testing.T) {
			p := ProviderConfig{ID: id, Models: api, ChatGPTModels: cached, GrokModels: cached, OAuthToken: &oauth.Token{AccessToken: "old"}}
			cfg := &Config{Providers: csync.NewMap[string, ProviderConfig]()}
			cfg.Providers.Set(id, p)
			require.Equal(t, api, p.UsableModels())
			require.Nil(t, cfg.GetModel(id, "cached"))
			require.False(t, cfg.IsModelAvailable(id, "cached"))
			require.True(t, cfg.IsModelAvailable(id, "configured"))
			require.Error(t, NewTestStore(cfg).SetProviderAPIKey(ScopeGlobal, id, p.OAuthToken))
		})
	}
}
