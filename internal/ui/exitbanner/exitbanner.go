// Package exitbanner renders what Crush prints after the TUI exits.
package exitbanner

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/x/ansi"
)

// FallbackWidth is used when stdout is not a terminal, so the banner still
// wraps to something sane when output is piped or captured.
const FallbackWidth = 80

// Render returns the exit banner using the active theme, or an empty string when
// there is nothing to print. A nil or untitled session means the resume hint is
// omitted, which for the compact banner leaves nothing at all.
func Render(t *styles.Styles, banner config.ExitBanner, sess *session.Session, width int) string {
	if width <= 0 {
		width = FallbackWidth
	}
	hasSession := sess != nil && sess.ID != ""

	switch banner {
	case config.ExitBannerNone:
		return ""

	case config.ExitBannerCompact:
		if !hasSession {
			return ""
		}
		return sessionResumeLines(t, sess, width)

	default:
		// Unrecognized values render the full banner rather than nothing.
		style := lipgloss.NewStyle().Padding(1, 3)
		contentWidth := width - style.GetHorizontalFrameSize()

		sections := []string{t.ExitBanner.Text.Width(contentWidth).Render("Thanks for using Crush!")}
		if hasSession {
			sections = append(sections, sessionResumeLines(t, sess, contentWidth))
		}
		return style.Render(strings.Join(sections, "\n\n"))
	}
}

// sessionResumeLines returns the "Session  <title>\nContinue crush -s <hash>"
// pair used by the exit banner.
func sessionResumeLines(t *styles.Styles, sess *session.Session, contentWidth int) string {
	title := strings.ReplaceAll(sess.Title, "\n", " ")

	labelWidth := lipgloss.Width("Session  ")
	titleWidth := contentWidth - labelWidth
	if titleWidth > 0 {
		title = ansi.Truncate(title, titleWidth, "…")
	}

	hash := session.HashID(sess.ID)[:7]
	sessionLine := t.ExitBanner.Label.Render("Session  ") + t.ExitBanner.Text.Render(title)
	continueLine := t.ExitBanner.Label.Render("Continue ") + t.ExitBanner.Text.Render("crush -s "+hash)
	return sessionLine + "\n" + continueLine
}
