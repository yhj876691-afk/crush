package dialog

import (
	"cmp"
	"fmt"
	"image"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/catwalk/v3/pkg/catwalk"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/common"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// ModelType represents the type of model to select.
type ModelType int

const (
	ModelTypeLarge ModelType = iota
	ModelTypeSmall
)

// String returns the string representation of the [ModelType].
func (mt ModelType) String() string {
	switch mt {
	case ModelTypeLarge:
		return "Large Task"
	case ModelTypeSmall:
		return "Small Task"
	default:
		return "Unknown"
	}
}

// Config returns the corresponding config model type.
func (mt ModelType) Config() config.SelectedModelType {
	switch mt {
	case ModelTypeLarge:
		return config.SelectedModelTypeLarge
	case ModelTypeSmall:
		return config.SelectedModelTypeSmall
	default:
		return ""
	}
}

// Placeholder returns the input placeholder for the model type.
func (mt ModelType) Placeholder() string {
	switch mt {
	case ModelTypeLarge:
		return largeModelInputPlaceholder
	case ModelTypeSmall:
		return smallModelInputPlaceholder
	default:
		return ""
	}
}

const (
	onboardingModelInputPlaceholder = "Choose a configured model"
	largeModelInputPlaceholder      = "Choose a model for large, complex tasks"
	smallModelInputPlaceholder      = "Choose a model for small, simple tasks"
)

// ModelsID is the identifier for the model selection dialog.
const ModelsID = "models"

const (
	defaultModelsDialogMaxWidth = 73
	onboardingHeaderHeight      = 2
)

// onboardingTopGap returns the empty lines kept between the header and the
// onboarding content. It shrinks on short terminals so the list keeps a
// usable number of rows.
func onboardingTopGap(height int) int {
	switch {
	case height >= 45:
		return 6
	case height >= 30:
		return 4
	default:
		return 2
	}
}

// Models represents a model selection dialog.
type Models struct {
	com          *common.Common
	isOnboarding bool

	modelType ModelType

	keyMap struct {
		Tab      key.Binding
		UpDown   key.Binding
		Select   key.Binding
		Next     key.Binding
		Previous key.Binding
		Close    key.Binding
	}
	list     *ModelsList
	input    textinput.Model
	help     help.Model
	listArea image.Rectangle

	lastClickTime time.Time
	lastClickID   string
}

var _ Dialog = (*Models)(nil)

// NewModels creates a new Models dialog.
func NewModels(com *common.Common, isOnboarding bool) *Models {
	t := com.Styles
	m := &Models{}
	m.com = com
	m.isOnboarding = isOnboarding

	help := help.New()
	help.Styles = t.DialogHelpStyles()

	m.help = help
	m.list = NewModelsList(t)
	m.list.Focus()
	m.list.SetSelected(0)

	m.input = textinput.New()
	m.input.SetVirtualCursor(false)
	m.input.Placeholder = onboardingModelInputPlaceholder
	m.input.SetStyles(com.Styles.TextInput)
	m.input.Focus()

	m.keyMap.Tab = key.NewBinding(
		key.WithKeys("tab", "shift+tab"),
		key.WithHelp("tab", "toggle type"),
	)
	m.keyMap.Select = key.NewBinding(
		key.WithKeys("enter", "ctrl+y"),
		key.WithHelp("enter", "confirm"),
	)
	m.keyMap.UpDown = upDownKey("choose")
	m.keyMap.Next = key.NewBinding(
		key.WithKeys("down", "ctrl+n"),
		key.WithHelp("↓", "next item"),
	)
	m.keyMap.Previous = key.NewBinding(
		key.WithKeys("up", "ctrl+p"),
		key.WithHelp("↑", "previous item"),
	)
	m.keyMap.Close = CloseKey
	m.setProviderItems()
	return m
}

// ID implements Dialog.
func (m *Models) ID() string {
	return ModelsID
}

func (m *Models) HandleMsg(msg tea.Msg) Action {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keyMap.Close):
			return ActionClose{}
		case key.Matches(msg, m.keyMap.Previous):
			m.list.Focus()
			if m.list.IsSelectedFirst() {
				m.list.SelectLast()
			} else {
				m.list.SelectPrev()
			}
			m.list.ScrollToSelected()
		case key.Matches(msg, m.keyMap.Next):
			m.list.Focus()
			if m.list.IsSelectedLast() {
				m.list.SelectFirst()
			} else {
				m.list.SelectNext()
			}
			m.list.ScrollToSelected()
		case key.Matches(msg, m.keyMap.Select):
			selectedItem := m.list.SelectedItem()
			if selectedItem == nil {
				break
			}

			modelItem, ok := selectedItem.(*ModelItem)
			if !ok {
				break
			}

			return ActionSelectModel{
				Model:     modelItem.SelectedModel(),
				ModelType: modelItem.SelectedModelType(),
			}
		case key.Matches(msg, m.keyMap.Tab):
			if m.isOnboarding {
				break
			}
			if m.modelType == ModelTypeLarge {
				m.modelType = ModelTypeSmall
			} else {
				m.modelType = ModelTypeLarge
			}
			m.setProviderItems()
		default:
			prevValue := m.input.Value()
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			value := m.input.Value()
			if value != prevValue {
				m.list.Focus()
				m.list.SetFilter(value)
				m.list.SelectFirst()
				m.list.ScrollToTop()
			}
			return ActionCmd{cmd}
		}
	case common.CoalescedWheelMsg:
		if image.Pt(msg.Mouse.X, msg.Mouse.Y).In(m.listArea) {
			m.list.ScrollBy(int(msg.DeltaY))
		}
	case tea.MouseClickMsg:
		return m.handleMouseClick(msg)
	}
	return nil
}

// handleMouseClick selects a model item under the pointer and selects it
// for use on a quick second click, matching the sessions dialog
// behavior. Clicks on group headers, spacers, and the scrollbar column
// neither select nor reset the double-click state.
func (m *Models) handleMouseClick(msg tea.MouseClickMsg) Action {
	if msg.Button != tea.MouseLeft {
		m.resetMouseClick()
		return nil
	}
	area := m.listArea
	area.Max.X = min(area.Max.X, area.Min.X+m.list.Width())
	point := image.Pt(msg.X, msg.Y)
	if !point.In(area) {
		m.resetMouseClick()
		return nil
	}
	index, _ := m.list.ItemIndexAtPosition(point.X-area.Min.X, point.Y-area.Min.Y)
	if index < 0 {
		m.resetMouseClick()
		return nil
	}
	modelItem, ok := m.list.ItemAt(index).(*ModelItem)
	if !ok {
		m.resetMouseClick()
		return nil
	}
	m.list.Focus()
	m.list.List.SetSelected(index)
	m.list.ScrollToSelected()
	now := time.Now()
	if m.lastClickID == modelItem.ID() && now.Sub(m.lastClickTime) <= sessionDoubleClickThreshold {
		m.resetMouseClick()
		return ActionSelectModel{
			Model:     modelItem.SelectedModel(),
			ModelType: modelItem.SelectedModelType(),
		}
	}
	m.lastClickTime = now
	m.lastClickID = modelItem.ID()
	return nil
}

func (m *Models) resetMouseClick() {
	m.lastClickTime = time.Time{}
	m.lastClickID = ""
}

// Cursor returns the cursor for the dialog.
func (m *Models) Cursor() *tea.Cursor {
	return InputCursor(m.com.Styles, m.input.Cursor())
}

// modelTypeRadioView returns the radio view for model type selection,
// using the short "Large"/"Small" labels when the full ones would not fit
// beside the title in width columns.
func (m *Models) modelTypeRadioView(width int) string {
	full := m.renderModelTypeRadio(ModelTypeLarge.String(), ModelTypeSmall.String())
	if lipgloss.Width(full) <= width {
		return full
	}
	return m.renderModelTypeRadio("Large", "Small")
}

func (m *Models) renderModelTypeRadio(largeLabel, smallLabel string) string {
	t := m.com.Styles
	textStyle := t.Radio.Label
	largeRadioStyle := t.Radio.Off
	smallRadioStyle := t.Radio.Off
	if m.modelType == ModelTypeLarge {
		largeRadioStyle = t.Radio.On
	} else {
		smallRadioStyle = t.Radio.On
	}

	largeRadio := largeRadioStyle.Padding(0, 1).Render()
	smallRadio := smallRadioStyle.Padding(0, 1).Render()

	return fmt.Sprintf("%s%s  %s%s",
		largeRadio, textStyle.Render(largeLabel),
		smallRadio, textStyle.Render(smallLabel))
}

// basePlaceholder returns the untruncated input placeholder.
func (m *Models) basePlaceholder() string {
	if m.isOnboarding {
		return onboardingModelInputPlaceholder
	}
	return m.modelType.Placeholder()
}

// Draw implements [Dialog].
func (m *Models) Draw(scr uv.Screen, area uv.Rectangle) *tea.Cursor {
	t := m.com.Styles
	f := newPickerFrame(t, area, defaultModelsDialogMaxWidth, defaultDialogHeight, &m.input, &m.help, m)
	// Ellipsize the placeholder instead of letting it cut off mid-word.
	m.input.Placeholder = ansi.Truncate(m.basePlaceholder(), f.inputWidth, "…")
	if m.isOnboarding {
		// Onboarding has no title or frame and sits below the header.
		f.IsOnboarding = true
		f.height = max(0, area.Dy()-t.Dialog.View.GetVerticalBorderSize()-
			onboardingHeaderHeight-onboardingTopGap(area.Dy()))
		f.AddPart(t.Dialog.PrimaryText.Render("Choose a configured model."))
	} else {
		f.Title = "Switch Model"
		const titleGap = 1
		f.TitleInfo = m.modelTypeRadioView(f.innerWidth - t.Dialog.Title.GetHorizontalFrameSize() -
			lipgloss.Width(f.Title) - titleGap)
	}
	f.addInput()

	msg := emptyNoMatches
	if !m.list.HasModels() {
		msg = "Add models in crushrc or crush.json and restart."
	}
	f.addList(m.list, m.list.VisibleCount() == 0, msg, nil)

	cur := m.Cursor()
	view := f.Render()
	m.listArea = f.listArea(area, view)

	if m.isOnboarding {
		cur = adjustOnboardingInputCursor(t, cur)
		DrawOnboardingCursor(scr, area, view, cur)
	} else {
		DrawCenterCursor(scr, area, view, cur)
	}
	return cur
}

// ShortHelp returns the short help view.
func (m *Models) ShortHelp() []key.Binding {
	if m.isOnboarding {
		return dialogHelp(m.keyMap.Select, m.keyMap.Close, m.keyMap.UpDown)
	}
	return dialogHelp(m.keyMap.Select, m.keyMap.Close, m.keyMap.UpDown, m.keyMap.Tab)
}

// FullHelp returns the full help view.
func (m *Models) FullHelp() [][]key.Binding {
	return [][]key.Binding{m.ShortHelp()}
}

// configuredProviders reads only the workspace's local configuration. Older
// workspace implementations expose it through Config alone.
func configuredProviders(com *common.Common) []catwalk.Provider {
	if ws, ok := com.Workspace.(interface{ KnownProviders() []catwalk.Provider }); ok {
		return ws.KnownProviders()
	}
	var providers []catwalk.Provider
	if cfg := com.Config(); cfg != nil && cfg.Providers != nil {
		for id, pc := range cfg.Providers.Seq2() {
			p := pc.ToProvider()
			p.ID = catwalk.InferenceProvider(id)
			providers = append(providers, p)
		}
	}
	return providers
}

func (m *Models) setProviderItems() {
	t := m.com.Styles
	cfg := m.com.Config()

	var selectedItemID string
	selectedType := m.modelType.Config()
	currentModel := cfg.Models[selectedType]
	recentItems := cfg.RecentModels[selectedType]

	itemsMap := make(map[string]*ModelItem)
	var groups []ModelGroup
	for _, provider := range configuredProviders(m.com) {
		id := string(provider.ID)
		if id == "" || cfg.Providers == nil {
			continue
		}
		pc, configured := cfg.Providers.Get(id)
		if !configured || pc.Disable {
			continue
		}
		provider.Name = cmp.Or(pc.Name, provider.Name, id)
		group := NewModelGroup(t, provider.Name, true)
		for _, model := range provider.Models {
			if model.ID == "" || itemsMap[modelKey(id, model.ID)] != nil {
				continue
			}
			model.Name = cmp.Or(model.Name, model.ID)
			item := NewModelItem(t, provider, model, m.modelType, false)
			group.AppendItems(item)
			itemsMap[item.ID()] = item
			if model.ID == currentModel.Model && id == currentModel.Provider {
				selectedItemID = item.ID()
			}
		}
		if len(group.Items) > 0 {
			groups = append(groups, group)
		}
	}

	if len(recentItems) > 0 {
		recentGroup := NewModelGroup(t, "Recently used", false)

		// Unlisted models are skipped, not pruned, so one whose provider is
		// only briefly missing returns with it.
		for _, recent := range recentItems {
			key := modelKey(recent.Provider, recent.Model)
			item, ok := itemsMap[key]
			if !ok {
				continue
			}

			// Show provider for recent items
			item = NewModelItem(t, item.prov, item.model, m.modelType, true)

			recentGroup.AppendItems(item)
			if recent.Model == currentModel.Model && recent.Provider == currentModel.Provider {
				selectedItemID = item.ID()
			}
		}

		if len(recentGroup.Items) > 0 {
			groups = append([]ModelGroup{recentGroup}, groups...)
		}
	}

	// Set model groups in the list.
	m.list.SetGroups(groups...)
	m.selectInitialModel(selectedItemID)

	// Update placeholder based on model type
	if !m.isOnboarding {
		m.input.Placeholder = m.modelType.Placeholder()
	}
}

func (m *Models) selectInitialModel(selectedItemID string) {
	if m.list.SetSelectedItem(selectedItemID) {
		m.list.ScrollToSelected()
		return
	}
	m.list.SelectFirst()
	m.list.ScrollToTop()
}

func modelKey(providerID, modelID string) string {
	if providerID == "" || modelID == "" {
		return ""
	}
	return providerID + ":" + modelID
}
