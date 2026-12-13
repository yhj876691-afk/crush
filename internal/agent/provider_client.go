package agent

import (
	"net/http"
	"os"
	"strings"
)

// The SDKs inherit credentials and custom headers from the process environment.
// Filter these before the per-provider transport sees the request, including
// debug logging. Never add credentials back to a redirected request.
func providerClient(client *http.Client, headers map[string]string, sdk, keyHeader, key string) *http.Client {
	if client == nil {
		client = &http.Client{}
	}
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	remove := map[string]bool{
		"Authorization": true, "X-Api-Key": true, "Api-Key": true, "X-Goog-Api-Key": true,
		"Openai-Organization": true, "Openai-Project": true, "Anthropic-Workspace-Id": true,
	}
	for line := range strings.SplitSeq(os.Getenv(sdk+"_CUSTOM_HEADERS"), "\n") {
		if name, _, ok := strings.Cut(line, ":"); ok {
			remove[http.CanonicalHeaderKey(strings.TrimSpace(name))] = true
		}
	}
	if key != "" {
		delete(remove, http.CanonicalHeaderKey(keyHeader))
	}
	for name := range headers {
		delete(remove, http.CanonicalHeaderKey(name))
	}
	// net/http forwards custom credential headers on redirects. Keep model
	// requests on the configured origin, including its scheme and port.
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		origin := via[0].URL
		if len(via) >= 10 || req.URL.Scheme != origin.Scheme || !strings.EqualFold(req.URL.Host, origin.Host) {
			return http.ErrUseLastResponse
		}
		return nil
	}
	client.Transport = providerHeaderFilter{base: base, remove: remove}
	return client
}

type providerHeaderFilter struct {
	base   http.RoundTripper
	remove map[string]bool
}

func (f providerHeaderFilter) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	for name := range f.remove {
		clone.Header.Del(name)
	}
	return f.base.RoundTrip(clone)
}
