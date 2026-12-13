package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/agent/hyper"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/charmbracelet/crush/internal/message"

	"charm.land/fantasy/providers/openai"
	"github.com/stretchr/testify/require"
)

func TestExtractPrismModel(t *testing.T) {
	t.Parallel()

	prismMetadata := func(header http.Header) fantasy.ProviderMetadata {
		metadata := &openai.ProviderMetadata{}
		hyper.HeaderFunc(header, metadata)
		return fantasy.ProviderMetadata{openai.Name: metadata}
	}

	t.Run("returns the routed model ID, name, and effort", func(t *testing.T) {
		t.Parallel()
		header := http.Header{}
		header.Set(hyper.PrismModelIDHeader, "prism-42")
		header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
		header.Set(hyper.PrismModelEffortIDHeader, "high")
		header.Set(hyper.PrismModelEffortNameHeader, "High")
		prism := extractPrismModel(prismMetadata(header))
		require.Equal(t, "prism-42", prism.ID)
		require.Equal(t, "GPT-5.2 Codex Max", prism.Name)
		require.Equal(t, "high", prism.EffortID)
		require.Equal(t, "High", prism.EffortName)
	})

	t.Run("returns no effort when the router did not report one", func(t *testing.T) {
		t.Parallel()
		header := http.Header{}
		header.Set(hyper.PrismModelIDHeader, "prism-42")
		header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
		prism := extractPrismModel(prismMetadata(header))
		require.Equal(t, "prism-42", prism.ID)
		require.Equal(t, "GPT-5.2 Codex Max", prism.Name)
		require.Empty(t, prism.EffortID)
		require.Empty(t, prism.EffortName)
	})

	t.Run("returns empty when not routed through Prism", func(t *testing.T) {
		t.Parallel()
		prism := extractPrismModel(fantasy.ProviderMetadata{})
		require.Empty(t, prism.ID)
		require.Empty(t, prism.Name)
		require.Empty(t, prism.EffortID)
		require.Empty(t, prism.EffortName)

		metadata := &openai.ProviderMetadata{
			ExtraFields: map[string]json.RawMessage{"remaining": json.RawMessage(`{"hypercredits": 10}`)},
		}
		prism = extractPrismModel(fantasy.ProviderMetadata{openai.Name: metadata})
		require.Empty(t, prism.ID)
		require.Empty(t, prism.Name)
		require.Empty(t, prism.EffortID)
		require.Empty(t, prism.EffortName)
	})

	t.Run("persisted on the assistant message", func(t *testing.T) {
		t.Parallel()
		header := http.Header{}
		header.Set(hyper.PrismModelIDHeader, "prism-42")
		header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
		header.Set(hyper.PrismModelEffortIDHeader, "high")
		header.Set(hyper.PrismModelEffortNameHeader, "High")

		msg := message.Message{}
		setPrismModel(&msg, extractPrismModel(prismMetadata(header)))
		require.Equal(t, "prism-42", msg.PrismModelID)
		require.Equal(t, "GPT-5.2 Codex Max", msg.PrismModelName)
		require.Equal(t, "high", msg.PrismModelEffortID)
		require.Equal(t, "High", msg.PrismModelEffortName)
	})
}

func prismTestModel(languageModel fantasy.LanguageModel) (Model, *config.ConfigStore) {
	selected := catwalk.Model{
		ID:               "prism",
		ContextWindow:    200000,
		DefaultMaxTokens: 10000,
	}
	providers := csync.NewMapFrom(map[string]config.ProviderConfig{
		hyper.Name: {
			ID:     hyper.Name,
			Models: []catwalk.Model{selected},
		},
	})
	store := config.NewTestStore(&config.Config{Providers: providers})
	model := Model{
		Model:        languageModel,
		CatwalkCfg:   selected,
		ModelCfg:     config.SelectedModel{Provider: hyper.Name, Model: selected.ID},
		ProviderName: hyper.DisplayName,
	}
	return model, store
}

func newPrismTestAgent(env fakeEnv, languageModel fantasy.LanguageModel) *sessionAgent {
	model, store := prismTestModel(languageModel)
	return NewSessionAgent(SessionAgentOptions{
		Models:       fixedModels(model, model),
		SystemPrompt: "test prompt",
		Sessions:     env.sessions,
		Messages:     env.messages,
		Cfg:          store,
	}).(*sessionAgent)
}

func TestSummarizeCapturesPrismModel(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set(hyper.PrismModelIDHeader, "prism-42")
	header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
	header.Set(hyper.PrismModelEffortIDHeader, "high")
	header.Set(hyper.PrismModelEffortNameHeader, "High")
	metadata := &openai.ProviderMetadata{}
	hyper.HeaderFunc(header, metadata)

	model := &fakePrismLanguageModel{metadata: fantasy.ProviderMetadata{openai.Name: metadata}}

	env := testEnv(t)
	agent := newPrismTestAgent(env, model)

	ctx := t.Context()
	sess, err := env.sessions.Create(ctx, "test")
	require.NoError(t, err)

	_, err = env.messages.Create(ctx, sess.ID, message.CreateMessageParams{
		Role:  message.User,
		Parts: []message.ContentPart{message.TextContent{Text: "hello"}},
	})
	require.NoError(t, err)

	require.NoError(t, agent.Summarize(ctx, sess.ID, agent.Model(), "", fantasy.ProviderOptions{}, nil))

	updated, err := env.sessions.Get(ctx, sess.ID)
	require.NoError(t, err)
	require.NotEmpty(t, updated.SummaryMessageID)

	summary, err := env.messages.Get(ctx, updated.SummaryMessageID)
	require.NoError(t, err)
	require.True(t, summary.IsSummaryMessage)
	require.Equal(t, "prism-42", summary.PrismModelID)
	require.Equal(t, "GPT-5.2 Codex Max", summary.PrismModelName)
	require.Equal(t, "high", summary.PrismModelEffortID)
	require.Equal(t, "High", summary.PrismModelEffortName)
}

func TestRunRecordsRoutedModelTokens(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set(hyper.PrismModelIDHeader, "prism-42")
	header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
	metadata := &openai.ProviderMetadata{}
	hyper.HeaderFunc(header, metadata)

	model := &fakePrismLanguageModel{metadata: fantasy.ProviderMetadata{openai.Name: metadata}}
	env := testEnv(t)
	agent := newPrismTestAgent(env, model)
	sess, err := env.sessions.Create(t.Context(), "test")
	require.NoError(t, err)
	_, err = env.messages.Create(t.Context(), sess.ID, message.CreateMessageParams{
		Role:  message.User,
		Parts: []message.ContentPart{message.TextContent{Text: "existing prompt"}},
	})
	require.NoError(t, err)

	_, err = agent.Run(t.Context(), SessionAgentCall{SessionID: sess.ID, Prompt: "hello"})
	require.NoError(t, err)
	updated, err := env.sessions.Get(t.Context(), sess.ID)
	require.NoError(t, err)
	require.Equal(t, int64(100), updated.PromptTokens)
	require.Equal(t, int64(10), updated.CompletionTokens)
}

func TestGenerateTitleRecordsRoutedModelTokens(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set(hyper.PrismModelIDHeader, "prism-42")
	header.Set(hyper.PrismModelNameHeader, "GPT-5.2 Codex Max")
	metadata := &openai.ProviderMetadata{}
	hyper.HeaderFunc(header, metadata)

	model := &fakePrismLanguageModel{metadata: fantasy.ProviderMetadata{openai.Name: metadata}}
	env := testEnv(t)
	agent := newPrismTestAgent(env, model)
	sess, err := env.sessions.Create(t.Context(), "test")
	require.NoError(t, err)

	agent.GenerateTitle(t.Context(), sess.ID, "hello")
	updated, err := env.sessions.Get(t.Context(), sess.ID)
	require.NoError(t, err)
	require.Equal(t, "A summary.", updated.Title)
	require.Equal(t, int64(100), updated.PromptTokens)
	require.Equal(t, int64(10), updated.CompletionTokens)
}

type fakePrismLanguageModel struct {
	metadata fantasy.ProviderMetadata
}

func (f *fakePrismLanguageModel) Provider() string { return hyper.Name }
func (f *fakePrismLanguageModel) Model() string    { return "prism" }

func (f *fakePrismLanguageModel) Generate(context.Context, fantasy.Call) (*fantasy.Response, error) {
	return nil, errors.New("not implemented")
}

func (f *fakePrismLanguageModel) Stream(context.Context, fantasy.Call) (fantasy.StreamResponse, error) {
	return func(yield func(fantasy.StreamPart) bool) {
		for _, part := range []fantasy.StreamPart{
			{Type: fantasy.StreamPartTypeTextStart, ID: "text-1"},
			{Type: fantasy.StreamPartTypeTextDelta, ID: "text-1", Delta: "A summary."},
			{Type: fantasy.StreamPartTypeTextEnd, ID: "text-1"},
			{
				Type:             fantasy.StreamPartTypeFinish,
				FinishReason:     fantasy.FinishReasonStop,
				Usage:            fantasy.Usage{InputTokens: 100, OutputTokens: 10, TotalTokens: 110},
				ProviderMetadata: f.metadata,
			},
		} {
			if !yield(part) {
				return
			}
		}
	}, nil
}

func (f *fakePrismLanguageModel) GenerateObject(context.Context, fantasy.ObjectCall) (*fantasy.ObjectResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakePrismLanguageModel) StreamObject(context.Context, fantasy.ObjectCall) (fantasy.ObjectStreamResponse, error) {
	return nil, errors.New("not implemented")
}
