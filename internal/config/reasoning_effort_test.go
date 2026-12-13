package config

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/stretchr/testify/require"
)

func TestConfig_ValidateReasoningEffort(t *testing.T) {
	t.Parallel()

	newConfig := func(models ...catwalk.Model) *Config {
		return &Config{
			Providers: csync.NewMapFrom(map[string]ProviderConfig{
				"openai": {
					ID:     "openai",
					Models: models,
				},
			}),
		}
	}

	t.Run("supported effort passes", func(t *testing.T) {
		t.Parallel()
		cfg := newConfig(catwalk.Model{
			ID: "gpt-5",
			Reasoning: catwalk.Reasoning{
				Thinking:     catwalk.ThinkingToggleable,
				EffortLevels: catwalk.NewEffortLevels("low", "medium", "high"),
			},
		})
		require.NoError(t, cfg.ValidateReasoningEffort("openai", "gpt-5", "high"))
	})

	t.Run("unsupported effort lists accepted values", func(t *testing.T) {
		t.Parallel()
		cfg := newConfig(catwalk.Model{
			ID: "gpt-5",
			Reasoning: catwalk.Reasoning{
				Thinking:     catwalk.ThinkingToggleable,
				EffortLevels: catwalk.NewEffortLevels("low", "medium", "high"),
			},
		})
		err := cfg.ValidateReasoningEffort("openai", "gpt-5", "ultra")
		require.Error(t, err)
		require.Contains(t, err.Error(), "does not support reasoning effort")
		require.Contains(t, err.Error(), `"ultra"`)
		require.Contains(t, err.Error(), "accepted values: low, medium, high")
	})

	t.Run("ID-only model offers five levels without an implicit request default", func(t *testing.T) {
		t.Parallel()
		model := catwalk.Model{ID: "local"}
		cfg := newConfig(model)
		require.Empty(t, EffectiveReasoningEffort(model, ""))
		for _, effort := range []string{"low", "medium", "high", "xhigh", "max"} {
			require.NoError(t, cfg.ValidateReasoningEffort("openai", model.ID, effort))
			require.Equal(t, effort, EffectiveReasoningEffort(model, effort))
		}
		require.Error(t, cfg.ValidateReasoningEffort("openai", model.ID, "ultra"))
	})

	t.Run("explicitly disabled reasoning rejects any effort", func(t *testing.T) {
		t.Parallel()
		cfg := newConfig(catwalk.Model{ID: "gpt-4o", Reasoning: catwalk.Reasoning{Thinking: catwalk.ThinkingNever}})
		err := cfg.ValidateReasoningEffort("openai", "gpt-4o", "low")
		require.Error(t, err)
		require.Contains(t, err.Error(), "does not support reasoning effort")
	})

	t.Run("unknown model errors", func(t *testing.T) {
		t.Parallel()
		cfg := newConfig(catwalk.Model{ID: "gpt-4o"})
		err := cfg.ValidateReasoningEffort("openai", "gpt-5", "low")
		require.Error(t, err)
		require.Contains(t, err.Error(), "not found")
	})

	t.Run("empty effort is rejected like any other value", func(t *testing.T) {
		t.Parallel()
		cfg := newConfig(catwalk.Model{
			ID: "gpt-5",
			Reasoning: catwalk.Reasoning{
				Thinking:     catwalk.ThinkingToggleable,
				EffortLevels: catwalk.NewEffortLevels("low", "medium", "high"),
			},
		})
		require.Error(t, cfg.ValidateReasoningEffort("openai", "gpt-5", ""))
	})
}
