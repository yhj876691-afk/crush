package config

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/stretchr/testify/require"
)

func TestProvidersUsesOnlyLocalDefinitions(t *testing.T) {
	t.Parallel()
	providers, err := Providers(&Config{})
	require.NoError(t, err)
	require.Empty(t, providers)

	cfg := &Config{Providers: csync.NewMap[string, ProviderConfig]()}
	cfg.Providers.Set("offline", ProviderConfig{Disable: true})
	cfg.Providers.Set("z", ProviderConfig{Models: []catwalk.Model{{ID: "mine"}}})
	cfg.Providers.Set("a", ProviderConfig{Models: []catwalk.Model{{ID: "first"}}})
	providers, err = Providers(cfg)
	require.NoError(t, err)
	require.Len(t, providers, 2)
	require.Equal(t, "a", string(providers[0].ID))
	require.Equal(t, "z", string(providers[1].ID))
	require.Equal(t, []catwalk.Model{{ID: "mine"}}, providers[1].Models)
}
