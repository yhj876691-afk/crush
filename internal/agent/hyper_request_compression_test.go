package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfiguredEndpointAndCredentials(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "unrelated-key")
	t.Setenv("OPENAI_ORG_ID", "unrelated-org")
	t.Setenv("OPENAI_CUSTOM_HEADERS", "X-Private: unrelated")
	for _, tc := range []struct {
		id, key, auth string
		headers       map[string]string
	}{
		{"local", "", "", nil},
		{"copilot", "", "", nil},
		{"hyper", "explicit-key", "Bearer explicit-key", nil},
		{"openrouter", "", "Custom local", map[string]string{"Authorization": "Custom local"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.Equal(t, "/custom/v1/chat/completions", r.URL.Path)
				assert.Empty(t, r.Header.Get("Content-Encoding"))
				assert.Empty(t, r.Header.Get("OpenAI-Organization"))
				assert.Empty(t, r.Header.Get("X-Initiator"))
				assert.Empty(t, r.Header.Get("X-Private"))
				assert.Equal(t, tc.auth, r.Header.Get("Authorization"))
				var body struct{ Model string }
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, "owner/test-model", body.Model)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"z","created":1,"model":"owner/test-model","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"Hi"},"finish_reason":"stop"}],"usage":{"prompt_tokens":2,"completion_tokens":2,"total_tokens":4}}`))
			}))
			defer srv.Close()
			c := &coordinator{cfg: config.NewTestStore(&config.Config{Options: &config.Options{}})}
			p, err := c.buildProvider(config.ProviderConfig{
				ID: tc.id, APIKey: tc.key, ExtraHeaders: tc.headers, BaseURL: srv.URL + "/custom/v1",
			}, config.SelectedModel{}, catwalk.TypeCompletions)
			require.NoError(t, err)
			lm, err := p.LanguageModel(t.Context(), "owner/test-model")
			require.NoError(t, err)
			_, err = lm.Generate(t.Context(), fantasy.Call{Prompt: fantasy.Prompt{
				{Role: fantasy.MessageRoleUser, Content: []fantasy.MessagePart{fantasy.TextPart{Text: strings.Repeat("hello ", 500)}}},
			}})
			require.NoError(t, err)
			require.EqualValues(t, 1, requests.Load())
		})
	}
}
