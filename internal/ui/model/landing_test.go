package model

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/catwalk/v3/pkg/catwalk"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/charmbracelet/crush/internal/ui/dialog"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

type setupWorkspace struct{ *testWorkspace }

func (setupWorkspace) KnownProviders() []catwalk.Provider { return nil }

func TestModelSetupView(t *testing.T) {
	t.Parallel()
	u := newTestUI()
	u.state = uiOnboarding
	u.keyMap = DefaultKeyMap()
	u.com.Workspace = setupWorkspace{&testWorkspace{cfg: &config.Config{Options: &config.Options{}}}}
	u.layout.main = image.Rect(0, 0, 76, 16)
	text := ansi.Strip(u.modelSetupView())
	for _, want := range []string{"crushrc", "crush.json", "api_key", `"models"`, "restart"} {
		require.Contains(t, text, want)
	}
	u.layout.main = image.Rect(0, 0, 36, 8)
	view := u.modelSetupView()
	require.LessOrEqual(t, lipgloss.Width(view), 36)
	require.LessOrEqual(t, lipgloss.Height(view), 8)
	require.Contains(t, ansi.Strip(view), "crush.json")
	u.handleKeyPressMsg(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	require.True(t, u.dialog.ContainsDialog(dialog.ModelsID))
	u.handleKeyPressMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	require.False(t, u.dialog.HasDialogs())
	require.Equal(t, uiOnboarding, u.state)
}

// As the landing page shrinks it drops its padding first, then the
// status columns and the model info, and keeps the working directory
// longest.
func TestLandingViewShrinksInOrder(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.state = uiLanding
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Options:   &config.Options{},
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	render := func(h int) []string {
		u.layout.main = image.Rect(0, 0, 80, h)
		// Only the rows that fit the area are drawn.
		lines := strings.Split(ansi.Strip(u.landingView()), "\n")
		return lines[:min(len(lines), h)]
	}

	full := strings.Join(render(20), "\n")
	require.Contains(t, full, "LSPs")
	require.Contains(t, full, "crush-test")

	fullHeight := landingFullHeight(lipgloss.Height(u.modelInfo(80)))
	for h := 1; h < 20; h++ {
		lines := render(h)
		out := strings.Join(lines, "\n")
		require.Containsf(t, out, "crush-test", "h=%d: working directory dropped:\n%s", h, out)
		if h < fullHeight && strings.Contains(out, "LSPs") {
			require.NotEqualf(t, "", strings.TrimSpace(lines[0]), "h=%d: padding kept over the status columns:\n%s", h, out)
		}
	}
	require.NotContains(t, strings.Join(render(4), "\n"), "LSPs", "status columns go before the model info")
}

// The landing page gives up the blank row above its header only when
// the full layout would not fit with it, measured against the model
// info it actually shows.
func TestLandingLayoutKeepsTopRowWhenFullLayoutFits(t *testing.T) {
	t.Parallel()

	u := newTestUI()
	u.state = uiLanding
	u.com.Workspace = &testWorkspace{cfg: &config.Config{
		Options:   &config.Options{},
		Providers: csync.NewMap[string, config.ProviderConfig](),
	}}
	fullHeight := landingFullHeight(lipgloss.Height(u.modelInfo(76)))
	require.Equal(t, 1, lipgloss.Height(u.modelInfo(76)), "test expects one-row model info")

	l := u.generateLayout(80, 24)
	require.Equal(t, 1, l.header.Min.Y, "80x24: blank row above the header dropped")
	require.GreaterOrEqual(t, l.main.Dy(), fullHeight)

	for h := 10; h <= 40; h++ {
		l := u.generateLayout(80, h)
		if l.header.Min.Y == 0 {
			require.Lessf(t, l.main.Dy()-1, fullHeight, "h=%d: top row dropped though the full layout fit", h)
		} else {
			require.GreaterOrEqualf(t, l.main.Dy(), fullHeight, "h=%d: top row kept on a short terminal", h)
		}
	}
}
