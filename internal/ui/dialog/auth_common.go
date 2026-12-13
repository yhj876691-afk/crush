package dialog

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/charmbracelet/crush/internal/ui/styles"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// authDialogMaxWidth is the widest a sign-in dialog grows, frame included.
const authDialogMaxWidth = 60

// authBase is the state every sign-in dialog shares: the common UI
// context, the progress spinner and the help bar.
type authBase struct {
	com     *common.Common
	spinner spinner.Model
	help    help.Model
}

// newAuthBase sets up the shared sign-in state with its spinner drawn in
// spinnerStyle.
func newAuthBase(com *common.Common, spinnerStyle lipgloss.Style) authBase {
	h := help.New()
	h.Styles = com.Styles.DialogHelpStyles()
	return authBase{
		com: com,
		spinner: spinner.New(
			spinner.WithSpinner(spinner.Dot),
			spinner.WithStyle(spinnerStyle),
		),
		help: h,
	}
}

// tickSpinner advances the spinner and schedules its next frame.
func (b *authBase) tickSpinner(msg spinner.TickMsg) Action {
	var cmd tea.Cmd
	b.spinner, cmd = b.spinner.Update(msg)
	if cmd == nil {
		return nil
	}
	return ActionCmd{cmd}
}

// authWidths returns a sign-in dialog's total width for area, capped at
// maxWidth, and its inner width: what is left inside the frame.
func authWidths(t *styles.Styles, area uv.Rectangle, maxWidth int) (width, inner int) {
	width = max(0, min(maxWidth, area.Dx()-t.Dialog.View.GetHorizontalBorderSize()))
	return width, width - t.Dialog.View.GetHorizontalFrameSize()
}

// authFrame fits the MCP prompt and verification URL between the title and help.
func authFrame(t *styles.Styles, width, height int, title string, parts []authPart, help string) string {
	rc := NewRenderContext(t, width)
	rc.Title = title
	rc.Help = help
	rc.AddPart(fitAuthParts(parts, height-rc.ChromeHeight()))
	return rc.Render()
}

// authPartKind says how a sign-in body part gives way on a short screen.
type authPartKind int

const (
	// authText is kept whole unless nothing else is left to shed.
	authText authPartKind = iota
	// authGap is one blank spacer row, dropped when short.
	authGap
	// authClip is cut down to as little as one row, ending in an
	// ellipsis, such as a long URL broken over several lines.
	authClip
)

// authPart is one piece of a sign-in dialog body.
type authPart struct {
	kind authPartKind
	text string
}

// authGapPart is one blank spacer row.
func authGapPart() authPart { return authPart{kind: authGap} }

// authTextPart is text kept whole while anything else can give way.
func authTextPart(text string) authPart { return authPart{text: text} }

// authClipPart is text that can be cut to one row with an ellipsis.
func authClipPart(text string) authPart { return authPart{kind: authClip, text: text} }

// authGapOrder lists the indexes of the blank spacers in parts in the
// order they are dropped: those between content from the bottom up,
// then the trailing ones, then the leading ones.
func authGapOrder(parts []authPart) []int {
	isText := func(p authPart) bool { return p.kind != authGap }
	first := slices.IndexFunc(parts, isText)
	if first < 0 {
		first = len(parts)
	}
	last := len(parts) - 1
	for last >= 0 && parts[last].kind == authGap {
		last--
	}
	var order []int
	for i := last; i > first; i-- {
		if parts[i].kind == authGap {
			order = append(order, i)
		}
	}
	for i := len(parts) - 1; i > max(last, first-1); i-- {
		order = append(order, i)
	}
	for i := first - 1; i >= 0; i-- {
		order = append(order, i)
	}
	return order
}

// fitAuthParts drops gaps before clipping URLs or truncating the MCP prompt.
func fitAuthParts(parts []authPart, rows int) string {
	parts = slices.Clone(parts)
	dropped := make([]bool, len(parts))
	over := func() int {
		if rows < 0 {
			return 0
		}
		h := 0
		for i, p := range parts {
			if !dropped[i] {
				h += lipgloss.Height(p.text)
			}
		}
		return h - rows
	}

	for _, i := range authGapOrder(parts) {
		if over() <= 0 {
			break
		}
		dropped[i] = true
	}
	kept := parts[:0]
	for i, p := range parts {
		if !dropped[i] {
			kept = append(kept, p)
		}
	}
	parts, dropped = kept, dropped[:len(kept)]
	clear(dropped)

	for i := len(parts) - 1; i >= 0; i-- {
		o := over()
		if o <= 0 {
			break
		}
		if h := lipgloss.Height(parts[i].text); parts[i].kind == authClip && h > 1 {
			parts[i].text = clampDialogLines(parts[i].text, max(1, h-o))
		}
	}

	var texts []string
	for _, p := range parts {
		texts = append(texts, p.text)
	}
	body := lipgloss.JoinVertical(lipgloss.Left, texts...)
	if len(texts) == 0 {
		body = ""
	}
	if rows >= 0 && lipgloss.Height(body) > rows {
		body = clampDialogLines(body, rows)
	}
	return body
}

// authEscKey is esc in a sign-in dialog: it cancels while a sign-in is
// still running, and once it is done (signed in, failed, or never
// started) there is nothing left to cancel, so it just exits.
func authEscKey(done bool) key.Binding {
	if done {
		return CloseKey
	}
	return cancelKey
}

// finishKey acknowledges a finished sign-in. Enter and esc both do it,
// since moving on is all that is left.
func finishKey(label string) key.Binding {
	return key.NewBinding(
		key.WithKeys("enter", "ctrl+y", "esc", "alt+esc"),
		key.WithHelp("enter", label),
	)
}

// authSpinnerLine renders a sign-in progress row: the spinner followed by
// msg, sized to width and inset by one cell.
func authSpinnerLine(t *styles.Styles, sp spinner.Model, width int, msg string) string {
	status := t.Dialog.OAuth.StatusText
	return status.
		Width(width).
		Padding(0, 1).
		Render(t.Dialog.OAuth.Success.Render(sp.View()) + status.Render(msg))
}

// authSuccessParts is the sign-in confirmation, sized to width and
// inset by one cell, between blank rows.
func authSuccessParts(t *styles.Styles, width int) []authPart {
	return []authPart{
		authGapPart(),
		authTextPart(t.Dialog.OAuth.Success.Width(width).Padding(0, 1).Render("Authentication successful!")),
		authGapPart(),
	}
}

// authErrorParts is a failed sign-in: an "Authentication failed." header
// and, when there is one, the reason below it, flattened onto one line
// and wrapped to width. Both are inset by one cell and framed by blank
// lines; the reason is cut short with an ellipsis when there is no room.
func authErrorParts(t *styles.Styles, width int, reason string) []authPart {
	header := t.Dialog.OAuth.ErrorText.
		Width(width).
		Padding(0, 1).
		Render("Authentication failed.")
	reason = strings.Join(strings.Fields(reason), " ")
	if reason == "" {
		return []authPart{authGapPart(), authTextPart(header), authGapPart()}
	}
	detail := t.Dialog.OAuth.StatusText.
		Width(width).
		Padding(0, 1).
		Render(reason)
	return []authPart{authGapPart(), authTextPart(header), authGapPart(), authClipPart(detail), authGapPart()}
}

// errText is the message of err, or "" when there is none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// authLinkBlock renders url as a hyperlink broken to fit width, inset by
// one cell, with label on the line above when there is one. id names the
// hyperlink so terminals treat its lines as one link. An empty url
// renders nothing.
func authLinkBlock(t *styles.Styles, width int, url, id, label string) string {
	if url == "" {
		return ""
	}
	const inset = 1
	text := wrappedLink(t.Dialog.OAuth.Link, url, "id="+id, width-2*inset)
	style := lipgloss.NewStyle()
	if label != "" {
		text = label + "\n" + text
		style = t.Dialog.OAuth.StatusText
	}
	return style.Width(width).Padding(0, inset).Render(text)
}

// wrappedLink renders url in style as a hyperlink broken at fixed
// character widths of at most width cells, rather than at hyphens, so it
// reads as one unbroken token. Each line carries its own hyperlink to
// the full URL, so clicking any of them opens it. params are the OSC 8
// hyperlink parameters, such as "id=oauth-verify".
func wrappedLink(style lipgloss.Style, url, params string, width int) string {
	link := style.Hyperlink(url, params)
	lines := strings.Split(ansi.Hardwrap(url, max(1, width), false), "\n")
	for i, line := range lines {
		lines[i] = link.Render(line)
	}
	return strings.Join(lines, "\n")
}
