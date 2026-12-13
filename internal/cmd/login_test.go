package cmd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLocalProviderCommands(t *testing.T) {
	for _, name := range []string{"login", "auth", "logout", "signout", "update-providers", "usage"} {
		_, _, err := rootCmd.Find([]string{name})
		require.Error(t, err, "unexpected provider command %s", name)
	}
	for _, name := range []string{"models", "stats", "session"} {
		cmd, _, err := rootCmd.Find([]string{name})
		require.NoError(t, err)
		require.Equal(t, name, cmd.Name())
	}
}
