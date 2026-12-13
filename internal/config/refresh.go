package config

import "context"

// RefreshCatalogs is retained for source compatibility. This build has no
// provider catalog and never refreshes or downloads model lists.
func (s *ConfigStore) RefreshCatalogs(context.Context) (bool, error) {
	return false, nil
}
