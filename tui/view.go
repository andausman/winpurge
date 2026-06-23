package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andausman/winpurge/scanner"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleBold     = lipgloss.NewStyle().Bold(true)
	styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	styleDim      = lipgloss.NewStyle().Faint(true)
	styleSelected = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	styleCursor   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("226"))
	styleSize     = lipgloss.NewStyle().Foreground(lipgloss.Color("81"))
	styleBar      = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	styleBarEmpty = lipgloss.NewStyle().Faint(true)
	styleWarning  = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	styleAdmin    = lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	styleSep      = lipgloss.NewStyle().Faint(true)
	styleGreen    = lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Bold(true)
	styleErr      = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	styleHelp     = lipgloss.NewStyle().Faint(true)
	styleJunk     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

func (m Model) View() string {
	switch m.screen {
	case screenScanning:
		return m.viewScanning()
	case screenOverview:
		return m.viewOverview()
	case screenDrilldown:
		return m.viewDrilldown()
	case screenConfirm:
		return m.viewConfirm()
	case screenDone:
		return m.viewDone()
	case screenVisualizer:
		return m.viewVisualizer()
	}
	return ""
}

// ── scanning ──────────────────────────────────────────────────────────────────

func (m Model) viewScanning() string {
	if m.scanErr != nil {
		return styleErr.Render("Scan error: "+m.scanErr.Error()) + "\n\nPress q to quit."
	}
	msg := "Scanning your disk..."
	if m.purgeResult != nil {
		msg = "Purging..."
	}
	return fmt.Sprintf("\n  %s  %s\n", m.spinner.View(), msg)
}

// ── overview ──────────────────────────────────────────────────────────────────

func (m Model) viewOverview() string {
	if m.scanResult == nil {
		return ""
	}
	var b strings.Builder

	b.WriteString(styleTitle.Render("WinPurge") + styleDim.Render(" — Free up space, instantly.") + "\n\n")

	cats := m.visibleCats()
	maxSize := int64(1)
	for _, cat := range cats {
		if cat.TotalSize > maxSize {
			maxSize = cat.TotalSize
		}
	}

	sep := styleSep.Render(strings.Repeat("─", 66))
	b.WriteString(sep + "\n")

	if len(cats) == 0 {
		b.WriteString(styleDim.Render("  Nothing found to clean. Your disk looks tidy!") + "\n")
	}

	for i, cat := range cats {
		allSel := m.allItemsSelected(cat)
		anySel := m.anyItemSelected(cat)

		checkbox := "[ ]"
		if allSel {
			checkbox = styleSelected.Render("[x]")
		} else if anySel {
			checkbox = styleSelected.Render("[-]")
		}

		cur := "  "
		if i == m.cursor {
			cur = styleCursor.Render("▶ ")
		}

		label := fmt.Sprintf("%-22s", cat.Label)
		sizeStr := styleSize.Render(fmt.Sprintf("%9s", scanner.FormatSize(cat.TotalSize)))
		bar := renderBar(cat.TotalSize, maxSize, 10)
		count := styleDim.Render(fmt.Sprintf("%d items", len(cat.Items)))

		adminBadge := ""
		if cat.RequiresAdmin && !m.isAdmin {
			adminBadge = " " + styleAdmin.Render("[↑ Admin]")
		}

		b.WriteString(fmt.Sprintf("%s%s %s  %s  %s  %s%s\n",
			cur, checkbox, label, sizeStr, bar, count, adminBadge))
	}

	b.WriteString(sep + "\n")
	b.WriteString(fmt.Sprintf("  %-32s %s\n",
		styleBold.Render("TOTAL FOUND"),
		styleSize.Render(scanner.FormatSize(m.scanResult.TotalFound))))

	if m.hasSelection() {
		b.WriteString(fmt.Sprintf("  %-32s %s\n",
			styleDim.Render("selected to purge"),
			styleSelected.Render(scanner.FormatSize(m.selectedSize()))))
	}
	if len(m.customItems) > 0 {
		b.WriteString(fmt.Sprintf("  %-32s %d item(s) from Disk Explorer\n",
			styleDim.Render("+ custom"),
			len(m.customItems)))
	}

	b.WriteString("\n")
	if !m.isAdmin {
		b.WriteString(styleAdmin.Render("  ↑ Some items require admin — relaunch as Administrator to include them.") + "\n")
	}
	b.WriteString(styleHelp.Render(
		"  space select  enter review items  a select all  d purge  v disk explorer  s rescan  q quit",
	) + "\n")
	b.WriteString(styleDim.Render(fmt.Sprintf("  Scanned in %v", m.scanResult.Duration.Round(time.Millisecond))) + "\n")

	return b.String()
}

// ── drill-down ────────────────────────────────────────────────────────────────

func (m Model) viewDrilldown() string {
	if m.drillCat == nil {
		return ""
	}
	var b strings.Builder

	b.WriteString(styleTitle.Render(m.drillCat.Label) +
		styleDim.Render(fmt.Sprintf("  %s  ·  %d items",
			scanner.FormatSize(m.drillCat.TotalSize),
			len(m.drillCat.Items))) + "\n\n")

	sel := m.itemSelected[m.drillCat.ID]
	selCount := 0
	for _, v := range sel {
		if v {
			selCount++
		}
	}
	b.WriteString(styleDim.Render(fmt.Sprintf("  %d of %d selected", selCount, len(m.drillCat.Items))) + "\n")

	sep := styleSep.Render(strings.Repeat("─", 70))
	b.WriteString(sep + "\n")

	for i, item := range m.drillCat.Items {
		checked := sel[item.Path]
		checkbox := "[ ]"
		if checked {
			checkbox = styleSelected.Render("[x]")
		}
		cur := "  "
		if i == m.drillCursor {
			cur = styleCursor.Render("▶ ")
		}

		nameCol := fmt.Sprintf("%-48s", truncate(item.Path, 48))
		sizeCol := styleSize.Render(fmt.Sprintf("%9s", scanner.FormatSize(item.Size)))
		age := styleDim.Render(relativeTime(item.ModTime))

		extras := ""
		if item.Warning != "" {
			extras += "  " + styleWarning.Render("⚠ "+item.Warning)
		}
		if item.RequiresAdmin && !m.isAdmin {
			extras += "  " + styleAdmin.Render("[↑ Admin]")
		}

		b.WriteString(fmt.Sprintf("%s%s %s  %s  %s%s\n",
			cur, checkbox, nameCol, sizeCol, age, extras))
	}

	b.WriteString(sep + "\n\n")
	b.WriteString(styleHelp.Render(
		"  space select/deselect  a toggle all  backspace/esc back  q quit",
	) + "\n")

	return b.String()
}

// ── confirm ───────────────────────────────────────────────────────────────────

func (m Model) viewConfirm() string {
	var b strings.Builder

	b.WriteString(styleBold.Render("Review & confirm purge") + "\n")
	b.WriteString(styleDim.Render("  Press enter on any category to review its items before purging.") + "\n\n")

	sep := styleSep.Render(strings.Repeat("─", 54))
	b.WriteString(sep + "\n")

	cats := m.selectedCats()
	var totalFreed int64
	var hasAdminItems bool

	for i, cat := range cats {
		sel := m.itemSelected[cat.ID]
		var catSize int64
		var catCount int
		for _, item := range cat.Items {
			if sel[item.Path] {
				catSize += item.Size
				catCount++
				if item.RequiresAdmin && !m.isAdmin {
					hasAdminItems = true
				}
			}
		}

		cur := "  "
		if i == m.confirmCursor {
			cur = styleCursor.Render("▶ ")
		}

		label := cat.Label
		if catCount < len(cat.Items) {
			label = fmt.Sprintf("%s (%d of %d)", cat.Label, catCount, len(cat.Items))
		} else {
			label = fmt.Sprintf("%s (%d items)", cat.Label, catCount)
		}

		reviewHint := styleDim.Render(" ← enter to review")
		if i == m.confirmCursor {
			reviewHint = styleHelp.Render(" ← enter to review")
		}

		b.WriteString(fmt.Sprintf("%s%-38s %s%s\n",
			cur,
			label,
			styleSize.Render(scanner.FormatSize(catSize)),
			reviewHint))
		totalFreed += catSize
	}

	if len(m.customItems) > 0 {
		var customSize int64
		for _, ci := range m.customItems {
			customSize += ci.Size
		}
		cur := "  "
		if m.confirmCursor == len(cats) {
			cur = styleCursor.Render("▶ ")
		}
		b.WriteString(fmt.Sprintf("%s%-38s %s\n",
			cur,
			fmt.Sprintf("Disk Explorer additions (%d items)", len(m.customItems)),
			styleSize.Render(scanner.FormatSize(customSize))))
		totalFreed += customSize
	}

	b.WriteString(sep + "\n")
	b.WriteString(fmt.Sprintf("  %-36s %s\n",
		styleBold.Render("TOTAL TO FREE:"),
		styleSelected.Render(scanner.FormatSize(totalFreed))))

	b.WriteString("\n")
	if hasAdminItems {
		b.WriteString(styleAdmin.Render("  ⚠ Some items require admin and will be skipped.") + "\n")
		b.WriteString(styleDim.Render("    Relaunch as Administrator to include them.") + "\n")
	}
	b.WriteString(styleWarning.Render("  This cannot be undone.") + "\n\n")
	b.WriteString(styleHelp.Render("  ↑↓ navigate  enter review items  d confirm purge  esc back  q cancel") + "\n")

	return b.String()
}

// ── done ──────────────────────────────────────────────────────────────────────

func (m Model) viewDone() string {
	var b strings.Builder

	if m.purgeErr != nil {
		b.WriteString(styleErr.Render("Purge failed: "+m.purgeErr.Error()) + "\n\n")
		b.WriteString(styleHelp.Render("  s scan again  q quit"))
		return b.String()
	}

	r := m.purgeResult
	b.WriteString(styleGreen.Render("✓ Purge complete.") + "\n\n")
	b.WriteString(fmt.Sprintf("  %-22s %s in %v\n",
		styleBold.Render("Freed:"),
		styleSelected.Render(scanner.FormatSize(r.TotalFreed)),
		r.Duration.Round(time.Millisecond)))
	b.WriteString(fmt.Sprintf("  %-22s %d\n", styleBold.Render("Items deleted:"), r.DeletedCount))

	if r.SkippedCount > 0 {
		b.WriteString(fmt.Sprintf("  %-22s %s\n",
			styleWarning.Render("Errors skipped:"),
			styleWarning.Render(fmt.Sprintf("%d  (see %s)", r.SkippedCount, r.LogPath))))
	}

	b.WriteString("\n")
	b.WriteString(styleHelp.Render("  s scan again  q quit") + "\n")
	return b.String()
}

// ── disk explorer ─────────────────────────────────────────────────────────────

func (m Model) viewVisualizer() string {
	var b strings.Builder

	if len(m.vizStack) == 0 {
		return ""
	}
	top := m.vizStack[len(m.vizStack)-1]

	// Breadcrumb
	breadcrumb := top.root
	b.WriteString(styleTitle.Render("Disk Explorer") + "  " + styleDim.Render(breadcrumb) + "\n\n")

	if m.vizLoading {
		b.WriteString(fmt.Sprintf("  %s  Sizing up %s...\n", m.spinner.View(), filepath.Base(top.root)))
		b.WriteString("\n" + styleHelp.Render("  esc back  q quit") + "\n")
		return b.String()
	}

	if len(top.nodes) == 0 {
		b.WriteString(styleDim.Render("  (empty or inaccessible)") + "\n")
		b.WriteString("\n" + styleHelp.Render("  esc/backspace back  q quit") + "\n")
		return b.String()
	}

	maxSize := top.nodes[0].Size // already sorted desc
	if maxSize == 0 {
		maxSize = 1
	}

	sep := styleSep.Render(strings.Repeat("─", 70))
	b.WriteString(sep + "\n")

	// Check if any item is in customItems
	inCustom := make(map[string]bool)
	for _, ci := range m.customItems {
		inCustom[ci.Path] = true
	}

	for i, node := range top.nodes {
		cur := "  "
		if i == top.cursor {
			cur = styleCursor.Render("▶ ")
		}

		// Append "/" to directory names — universally understood, no emoji needed.
		displayName := node.Name
		if node.IsDir {
			displayName += "/"
		}
		nameCol := fmt.Sprintf("%-36s", truncate(displayName, 36))
		sizeCol := styleSize.Render(fmt.Sprintf("%9s", scanner.FormatSize(node.Size)))
		bar := renderBar(node.Size, maxSize, 12)

		junkTag := ""
		if node.IsJunk {
			junkTag = "  " + styleJunk.Render("⊘ "+node.JunkNote)
		}

		addedTag := ""
		if inCustom[node.Path] {
			addedTag = "  " + styleSelected.Render("✓ added")
		}

		b.WriteString(fmt.Sprintf("%s %s  %s  %s%s%s\n",
			cur, nameCol, sizeCol, bar, junkTag, addedTag))
	}

	b.WriteString(sep + "\n\n")

	if len(m.customItems) > 0 {
		b.WriteString(styleDim.Render(fmt.Sprintf("  %d item(s) added to clean list", len(m.customItems))) + "\n")
	}
	b.WriteString(styleHelp.Render(
		"  ↑↓ navigate  enter drill-in  c add to clean  backspace/esc back  q quit",
	) + "\n")

	return b.String()
}

// ── render helpers ────────────────────────────────────────────────────────────

func renderBar(value, max int64, width int) string {
	if max == 0 {
		return styleBarEmpty.Render(strings.Repeat("░", width))
	}
	filled := int(float64(value) / float64(max) * float64(width))
	if filled > width {
		filled = width
	}
	return styleBar.Render(strings.Repeat("█", filled)) +
		styleBarEmpty.Render(strings.Repeat("░", width-filled))
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return "…" + string(runes[len(runes)-(max-1):])
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < 24*time.Hour:
		return "today"
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dw ago", int(d.Hours()/(24*7)))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(d.Hours()/(24*30)))
	default:
		return fmt.Sprintf("%dyr ago", int(d.Hours()/(24*365)))
	}
}
