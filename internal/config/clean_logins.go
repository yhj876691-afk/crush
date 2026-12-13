package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/crush/internal/fsext"
	"github.com/tidwall/gjson"
)

// CopyAPIKeys reads only the saved global data file. Older versions mirrored
// some account tokens into api_key, so skip providers with OAuth data.
func CopyAPIKeys(from, to string) error {
	data, err := fsext.ReadFile(from)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read saved provider credentials: %w", err)
	}
	if !json.Valid(data) {
		return fmt.Errorf("saved provider credentials in %s are not valid JSON", from)
	}
	providers := make(map[string]map[string]string)
	for id, provider := range gjson.GetBytes(data, "providers").Map() {
		key := provider.Get("api_key")
		if key.Type == gjson.String && key.Str != "" && !provider.Get("oauth").Exists() {
			providers[id] = map[string]string{"api_key": key.Str}
		}
	}
	if len(providers) == 0 {
		return nil
	}
	out, err := json.Marshal(map[string]any{"providers": providers})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	return atomicWriteFile(to, out, 0o600)
}
