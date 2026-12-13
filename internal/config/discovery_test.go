package config

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func isolateLoadEnv(t *testing.T) (workDir, dataDir string) {
	t.Helper()
	isolated := t.TempDir()
	t.Setenv("HOME", isolated)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(isolated, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(isolated, ".local", "share"))
	t.Setenv("CRUSH_GLOBAL_CONFIG", filepath.Join(isolated, ".config", "crush"))
	t.Setenv("CRUSH_GLOBAL_DATA", filepath.Join(isolated, ".local", "share", "crush"))
	return t.TempDir(), t.TempDir()
}

func loadIsolated(t *testing.T, workDir string) *ConfigStore {
	t.Helper()
	store, err := Load(t.Context(), workDir, filepath.Join(workDir, ".crush"), false)
	require.NoError(t, err)
	return store
}

func TestLocalModelsIgnoreDiscoveryOnLoadAndReload(t *testing.T) {
	workDir, _ := isolateLoadEnv(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)
	t.Setenv("CATWALK_URL", server.URL)
	t.Setenv("HYPER_URL", server.URL)
	write := func(id string) {
		t.Helper()
		data := fmt.Sprintf(`{"providers": {
			"local": {"base_url":%[1]q,"discover_models":true,"models":[{"id":""},{"id":%[2]q}],
				"catalog":{"url":"/models","program":"."}},
			"empty": {"base_url":%[1]q,"discover_models":true}
		}}`, server.URL, id)
		require.NoError(t, os.WriteFile(filepath.Join(workDir, "crush.json"), []byte(data), 0o600))
	}
	write("a")
	store := loadIsolated(t, workDir)
	require.Len(t, store.KnownProviders(), 1)
	require.Equal(t, "a", store.Config().LargeModel().ID)
	write("b")
	require.NoError(t, store.ReloadFromDisk(t.Context()))
	changed, err := store.RefreshCatalogs(t.Context())
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, "b", store.Config().LargeModel().ID)
	require.False(t, store.Config().IsModelAvailable("local", "a"))
	require.Zero(t, requests.Load())
}
