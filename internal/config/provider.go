package config

import "charm.land/catwalk/v3/pkg/catwalk"

// Providers exposes the locally configured provider list to callers using the
// original interface. There is no shared catalog, cache or network lookup.
func Providers(cfg *Config) ([]catwalk.Provider, error) {
	return cfg.ConfiguredProviders(), nil
}
