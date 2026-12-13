package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// cleanProject sets up a clean start the way --clean does and returns a
// project that has every kind of file Crush would otherwise read.
func cleanProject(t *testing.T) (workDir, scratch string) {
	t.Helper()
	scratch = t.TempDir()
	t.Setenv("CRUSH_CLEAN", "true")
	t.Setenv("CRUSH_GLOBAL_CONFIG", filepath.Join(scratch, "config"))
	t.Setenv("CRUSH_GLOBAL_DATA", filepath.Join(scratch, "data"))
	t.Setenv("CRUSH_SKILLS_DIR", filepath.Join(scratch, "skills"))

	workDir = t.TempDir()
	write := func(rel, content string) {
		path := filepath.Join(workDir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o755))
	}
	write("crush.json", `{"mcp": {"project": {"command": "project-mcp"}}}`)
	write(".crush/plugins/plugin.sh", "touch "+filepath.Join(workDir, "plugin-ran")+"\n")
	write("AGENTS.md", "# Project rules")
	write("main.go", "package main")
	write(".agents/skills/project-skill/SKILL.md", "---\nname: project-skill\ndescription: x\n---\n")
	return workDir, scratch
}

func TestCleanReadsNothingFromTheProject(t *testing.T) {
	workDir, scratch := cleanProject(t)

	require.Equal(t, []string{
		filepath.Join(scratch, "config", "crush.json"),
		filepath.Join(scratch, "config", "crushrc"),
		filepath.Join(scratch, "data", "crush.json"),
	}, lookupConfigs(workDir), "only the scratch globals are read")

	store, err := Load(t.Context(), workDir, filepath.Join(scratch, "project"), false)
	require.NoError(t, err)
	cfg := store.Config()

	require.Empty(t, cfg.MCP, "the project's crush.json is not read")
	require.NoFileExists(t, filepath.Join(workDir, "plugin-ran"), "the project's plugins do not run")
	require.Empty(t, cfg.Options.ContextPaths, "no context files are read")
	for _, p := range cfg.Options.GlobalContextPaths {
		require.True(t, isWithin(scratch, p), "global context %s comes from the scratch directory", p)
	}
	require.Equal(t, []string{filepath.Join(scratch, "skills")}, cfg.Options.SkillsPaths)
	require.NotNil(t, cfg.Options.AutoLSP)
	require.False(t, *cfg.Options.AutoLSP, "no LSP starts from the project's markers")

	needsInit, err := ProjectNeedsInitialization(store)
	require.NoError(t, err)
	require.False(t, needsInit, "a clean start does not offer to write into the project")
}

// What onboarding writes into the scratch global data still applies.
func TestCleanKeepsWhatItWrites(t *testing.T) {
	workDir, scratch := cleanProject(t)
	require.NoError(t, os.MkdirAll(filepath.Join(scratch, "data"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(scratch, "data", "crush.json"),
		[]byte(`{"options": {"auto_lsp": true}}`), 0o600))

	store, err := Load(t.Context(), workDir, filepath.Join(scratch, "project"), false)
	require.NoError(t, err)
	require.True(t, *store.Config().Options.AutoLSP)
}

func TestNotCleanReadsTheProject(t *testing.T) {
	workDir, _ := cleanProject(t)
	t.Setenv("CRUSH_CLEAN", "")

	paths := lookupConfigs(workDir)
	require.True(t, slices.ContainsFunc(paths, func(p string) bool {
		return filepath.Base(p) == "crush.json" && isWithin(workDir, p)
	}), "without --clean the project's crush.json is read")
	require.False(t, IsClean())
}

func isWithin(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

func TestCleanCopiesOnlyStringAPIKeys(t *testing.T) {
	realData := filepath.Join(t.TempDir(), "crush.json")
	original := []byte(`{
		"options": {"default_mode": "yolo"},
		"mcp": {"real": {"command": "real-mcp"}},
		"models": {"large": {"model": "big", "provider": "my.api"}},
		"providers": {
			"my.api": {"api_key": "$MY_KEY", "base_url": "https://keep.out"},
			"sub": {"api_key": "old", "oauth": {"access_token": "old"}},
			"invalid": {"api_key": 12}, "empty": {"api_key": ""}
		}
	}`)
	require.NoError(t, os.WriteFile(realData, original, 0o600))
	_, scratch := cleanProject(t)
	to := filepath.Join(scratch, "data", "crush.json")
	require.NoError(t, CopyAPIKeys(realData, to))
	copied, err := os.ReadFile(to)
	require.NoError(t, err)
	require.JSONEq(t, `{"providers":{"my.api":{"api_key":"$MY_KEY"}}}`, string(copied))
	unchanged, err := os.ReadFile(realData)
	require.NoError(t, err)
	require.Equal(t, original, unchanged)
}

func TestCopyAPIKeysWithoutSavedKeys(t *testing.T) {
	from := filepath.Join(t.TempDir(), "crush.json")
	to := filepath.Join(t.TempDir(), "data", "crush.json")
	require.NoError(t, CopyAPIKeys(from, to))
	require.NoFileExists(t, to)
	require.NoError(t, os.WriteFile(from, []byte(`{"providers":{"sub":{"oauth":{},"api_key":"old"}}}`), 0o600))
	require.NoError(t, CopyAPIKeys(from, to))
	require.NoFileExists(t, to)
}

func TestCleanRunsNoPluginsForCustomKeys(t *testing.T) {
	realConfig := t.TempDir()
	t.Setenv("CRUSH_GLOBAL_CONFIG", realConfig)
	marker := filepath.Join(t.TempDir(), "plugin-ran")
	pluginDir := filepath.Join(realConfig, "plugins")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "p.sh"), []byte("touch "+marker+"\n"), 0o644))
	realData := filepath.Join(t.TempDir(), "crush.json")
	require.NoError(t, os.WriteFile(realData, []byte(`{"providers": {"custom": {"api_key": "k"}}}`), 0o600))
	require.NoError(t, CopyAPIKeys(realData, filepath.Join(t.TempDir(), "crush.json")))
	require.NoFileExists(t, marker)
}
