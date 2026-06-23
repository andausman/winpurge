package tui

import (
	"github.com/andausman/winpurge/cleaner"
	"github.com/andausman/winpurge/scanner"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	screenScanning screen = iota
	screenOverview
	screenDrilldown
	screenConfirm
	screenDone
	screenVisualizer
)

// ── message types ────────────────────────────────────────────────────────────

type scanDoneMsg struct {
	result *scanner.ScanResult
	err    error
}

type purgeDoneMsg struct {
	result *cleaner.PurgeResult
	err    error
}

type vizLoadedMsg struct {
	root  string
	nodes []*scanner.DiskNode
	err   error
}

// vizLevel is one entry in the Disk Explorer navigation stack.
type vizLevel struct {
	root   string
	nodes  []*scanner.DiskNode
	cursor int
}

// ── model ────────────────────────────────────────────────────────────────────

type Model struct {
	screen  screen
	width   int
	height  int
	spinner spinner.Model
	isAdmin bool

	// Scan
	scanResult *scanner.ScanResult
	scanErr    error

	// Overview cursor
	cursor int

	// Drill-down
	drillCat    *scanner.Category
	drillCursor int
	drillReturn screen // which screen to go back to after drill-down

	// Selection: per-category per-item
	itemSelected map[scanner.CategoryID]map[string]bool
	// Items added from Disk Explorer ("Add to clean")
	customItems []scanner.FileEntry

	// Confirm screen cursor (navigates between selected categories)
	confirmCursor int

	// Purge result
	purgeResult *cleaner.PurgeResult
	purgeErr    error

	// Disk Explorer
	vizStack   []vizLevel
	vizLoading bool
}

func New(isAdmin bool) Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	return Model{
		screen:       screenScanning,
		spinner:      sp,
		isAdmin:      isAdmin,
		itemSelected: make(map[scanner.CategoryID]map[string]bool),
		drillReturn:  screenOverview,
	}
}

// ── Init / Update ────────────────────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, doScan(m.isAdmin))
}

func doScan(isAdmin bool) tea.Cmd {
	return func() tea.Msg {
		result, err := scanner.Scan(isAdmin)
		return scanDoneMsg{result: result, err: err}
	}
}

func doPurge(items []scanner.FileEntry) tea.Cmd {
	return func() tea.Msg {
		result, err := cleaner.Purge(items)
		return purgeDoneMsg{result: result, err: err}
	}
}

func doLoadViz(root string) tea.Cmd {
	return func() tea.Msg {
		nodes, err := scanner.ScanDiskLevel(root)
		return vizLoadedMsg{root: root, nodes: nodes, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m.handleKey(msg)

	case spinner.TickMsg:
		if m.screen == screenScanning || m.vizLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case scanDoneMsg:
		if msg.err != nil {
			m.scanErr = msg.err
		} else {
			m.scanResult = msg.result
			m.screen = screenOverview
			m.cursor = 0
			for _, cat := range m.scanResult.Categories {
				m.itemSelected[cat.ID] = make(map[string]bool)
			}
		}

	case purgeDoneMsg:
		m.purgeResult = msg.result
		m.purgeErr = msg.err
		m.screen = screenDone

	case vizLoadedMsg:
		m.vizLoading = false
		if msg.err == nil && len(m.vizStack) > 0 {
			top := len(m.vizStack) - 1
			if m.vizStack[top].root == msg.root {
				m.vizStack[top].nodes = msg.nodes
			}
		}
	}

	return m, nil
}

// ── key routing ──────────────────────────────────────────────────────────────

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenOverview:
		return m.handleOverviewKey(msg)
	case screenDrilldown:
		return m.handleDrillKey(msg)
	case screenConfirm:
		return m.handleConfirmKey(msg)
	case screenDone:
		return m.handleDoneKey(msg)
	case screenVisualizer:
		return m.handleVizKey(msg)
	}
	return m, nil
}

// ── overview ─────────────────────────────────────────────────────────────────

func (m Model) handleOverviewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cats := m.visibleCats()
	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(cats)-1 {
			m.cursor++
		}
	case " ":
		if len(cats) == 0 {
			break
		}
		cat := cats[m.cursor]
		all := m.allItemsSelected(cat)
		for _, item := range cat.Items {
			m.itemSelected[cat.ID][item.Path] = !all
		}
	case "a", "A":
		for _, cat := range cats {
			for _, item := range cat.Items {
				m.itemSelected[cat.ID][item.Path] = true
			}
		}
	case "enter":
		if len(cats) == 0 {
			break
		}
		m.drillCat = cats[m.cursor]
		m.drillCursor = 0
		m.drillReturn = screenOverview
		m.screen = screenDrilldown
	case "d", "D":
		if m.hasSelection() {
			m.confirmCursor = 0
			m.screen = screenConfirm
		}
	case "v", "V":
		root := `C:\`
		m.vizStack = []vizLevel{{root: root}}
		m.vizLoading = true
		m.screen = screenVisualizer
		return m, tea.Batch(m.spinner.Tick, doLoadViz(root))
	case "s", "S":
		m.screen = screenScanning
		m.scanResult = nil
		m.cursor = 0
		m.itemSelected = make(map[scanner.CategoryID]map[string]bool)
		m.customItems = nil
		return m, tea.Batch(m.spinner.Tick, doScan(m.isAdmin))
	}
	return m, nil
}

// ── drill-down ────────────────────────────────────────────────────────────────

func (m Model) handleDrillKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.drillCat.Items
	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "up", "k":
		if m.drillCursor > 0 {
			m.drillCursor--
		}
	case "down", "j":
		if m.drillCursor < len(items)-1 {
			m.drillCursor++
		}
	case " ":
		item := items[m.drillCursor]
		m.itemSelected[m.drillCat.ID][item.Path] = !m.itemSelected[m.drillCat.ID][item.Path]
	case "a", "A":
		all := m.allItemsSelected(m.drillCat)
		for _, item := range items {
			m.itemSelected[m.drillCat.ID][item.Path] = !all
		}
	case "backspace", "esc":
		m.screen = m.drillReturn
	}
	return m, nil
}

// ── confirm ───────────────────────────────────────────────────────────────────

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cats := m.selectedCats()
	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "up", "k":
		if m.confirmCursor > 0 {
			m.confirmCursor--
		}
	case "down", "j":
		if m.confirmCursor < len(cats)-1 {
			m.confirmCursor++
		}
	case "enter":
		if m.confirmCursor < len(cats) {
			m.drillCat = cats[m.confirmCursor]
			m.drillCursor = 0
			m.drillReturn = screenConfirm
			m.screen = screenDrilldown
		}
	case "esc":
		m.screen = screenOverview
	case "d", "D":
		items := m.selectedItems()
		if len(items) > 0 {
			m.screen = screenScanning
			return m, doPurge(items)
		}
	}
	return m, nil
}

// ── done ──────────────────────────────────────────────────────────────────────

func (m Model) handleDoneKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "s", "S":
		m.screen = screenScanning
		m.scanResult = nil
		m.purgeResult = nil
		m.cursor = 0
		m.itemSelected = make(map[scanner.CategoryID]map[string]bool)
		m.customItems = nil
		return m, tea.Batch(m.spinner.Tick, doScan(m.isAdmin))
	}
	return m, nil
}

// ── disk explorer ─────────────────────────────────────────────────────────────

func (m Model) handleVizKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.vizStack) == 0 {
		return m, nil
	}
	top := len(m.vizStack) - 1

	switch msg.String() {
	case "q", "Q":
		return m, tea.Quit
	case "up", "k":
		if m.vizStack[top].cursor > 0 {
			m.vizStack[top].cursor--
		}
	case "down", "j":
		if m.vizStack[top].cursor < len(m.vizStack[top].nodes)-1 {
			m.vizStack[top].cursor++
		}
	case "enter":
		nodes := m.vizStack[top].nodes
		cur := m.vizStack[top].cursor
		if cur < len(nodes) && nodes[cur].IsDir {
			newRoot := nodes[cur].Path
			m.vizStack = append(m.vizStack, vizLevel{root: newRoot})
			m.vizLoading = true
			return m, tea.Batch(m.spinner.Tick, doLoadViz(newRoot))
		}
	case "backspace", "esc":
		if len(m.vizStack) <= 1 {
			m.vizStack = nil
			m.screen = screenOverview
		} else {
			m.vizStack = m.vizStack[:top]
		}
	case "c", "C":
		nodes := m.vizStack[top].nodes
		cur := m.vizStack[top].cursor
		if cur < len(nodes) {
			n := nodes[cur]
			// Don't add duplicates
			for _, ci := range m.customItems {
				if ci.Path == n.Path {
					return m, nil
				}
			}
			m.customItems = append(m.customItems, scanner.FileEntry{
				Path:    n.Path,
				Name:    n.Name,
				Size:    n.Size,
				IsDir:   n.IsDir,
				Warning: "added from Disk Explorer",
			})
		}
	}
	return m, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (m Model) visibleCats() []*scanner.Category {
	if m.scanResult == nil {
		return nil
	}
	var out []*scanner.Category
	for _, cat := range m.scanResult.Categories {
		if len(cat.Items) > 0 {
			out = append(out, cat)
		}
	}
	return out
}

func (m Model) selectedCats() []*scanner.Category {
	if m.scanResult == nil {
		return nil
	}
	var out []*scanner.Category
	for _, cat := range m.scanResult.Categories {
		if m.anyItemSelected(cat) {
			out = append(out, cat)
		}
	}
	return out
}

func (m Model) allItemsSelected(cat *scanner.Category) bool {
	if len(cat.Items) == 0 {
		return false
	}
	sel := m.itemSelected[cat.ID]
	for _, item := range cat.Items {
		if !sel[item.Path] {
			return false
		}
	}
	return true
}

func (m Model) anyItemSelected(cat *scanner.Category) bool {
	sel := m.itemSelected[cat.ID]
	for _, item := range cat.Items {
		if sel[item.Path] {
			return true
		}
	}
	return false
}

func (m Model) hasSelection() bool {
	if m.scanResult == nil {
		return false
	}
	for _, cat := range m.scanResult.Categories {
		if m.anyItemSelected(cat) {
			return true
		}
	}
	return len(m.customItems) > 0
}

func (m Model) selectedItems() []scanner.FileEntry {
	var items []scanner.FileEntry
	if m.scanResult != nil {
		for _, cat := range m.scanResult.Categories {
			sel := m.itemSelected[cat.ID]
			for _, item := range cat.Items {
				if sel[item.Path] {
					items = append(items, item)
				}
			}
		}
	}
	items = append(items, m.customItems...)
	return items
}

func (m Model) selectedSize() int64 {
	var total int64
	if m.scanResult != nil {
		for _, cat := range m.scanResult.Categories {
			sel := m.itemSelected[cat.ID]
			for _, item := range cat.Items {
				if sel[item.Path] {
					total += item.Size
				}
			}
		}
	}
	for _, item := range m.customItems {
		total += item.Size
	}
	return total
}
