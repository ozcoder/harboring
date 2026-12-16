package modes

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/harboring/harboring/internal/har"
	"github.com/harboring/harboring/internal/theme"
)

type CookiesSection int

const (
	CookiesSectionStats CookiesSection = iota
	CookiesSectionList
)

type CookiesModel struct {
	entries    []*har.EntryDetails
	rawEntries []*har.Node
	theme      *theme.Engine
	width      int
	height     int
	emoji      bool
	warnBytes  int
	cookieIdxs []int
	oversized  map[int]bool
	active     CookiesSection
	scrollPos  map[CookiesSection]int
	selection  map[CookiesSection]int
	hScroll    int
}

func NewCookiesModel(entries []*har.EntryDetails, rawEntries []*har.Node, th *theme.Engine, emoji bool, warnBytes int) CookiesModel {
	m := CookiesModel{
		entries:    entries,
		rawEntries: rawEntries,
		theme:      th,
		width:      80,
		height:     24,
		emoji:      emoji,
		warnBytes:  warnBytes,
		cookieIdxs: make([]int, 0),
		oversized:  make(map[int]bool),
		active:     CookiesSectionList,
		scrollPos:  make(map[CookiesSection]int),
		selection:  make(map[CookiesSection]int),
	}
	m.compute()
	return m
}

func (m *CookiesModel) compute() {
	m.cookieIdxs = m.cookieIdxs[:0]
	m.oversized = make(map[int]bool)
	for i, raw := range m.rawEntries {
		if raw == nil {
			continue
		}
		hasCookies, over := m.entryHasCookies(raw, m.warnBytes)
		if hasCookies {
			m.cookieIdxs = append(m.cookieIdxs, i)
			if over {
				m.oversized[i] = true
			}
		}
	}
}

func (m *CookiesModel) entryHasCookies(entry *har.Node, warnBytes int) (has bool, oversized bool) {
	var req, resp *har.Node
	for _, child := range entry.Children {
		if child.Key == "request" {
			req = child
		}
		if child.Key == "response" {
			resp = child
		}
	}
	checkNode := func(n *har.Node) {
		if n == nil || n.Kind != har.Array {
			return
		}
		for _, c := range n.Children {
			if c.Kind != har.Object {
				continue
			}
			has = true
			var name, value string
			for _, f := range c.Children {
				if f.Key == "name" && f.Kind == har.String {
					name = fmt.Sprintf("%v", f.Value)
				}
				if f.Key == "value" && f.Kind == har.String {
					value = fmt.Sprintf("%v", f.Value)
				}
			}
			if len(name)+len(value) > warnBytes {
				oversized = true
			}
		}
	}
	if req != nil {
		for _, child := range req.Children {
			if child.Key == "cookies" {
				checkNode(child)
			}
		}
	}
	if resp != nil {
		for _, child := range resp.Children {
			if child.Key == "cookies" {
				checkNode(child)
			}
		}
	}
	return has, oversized
}

func (m *CookiesModel) SetViewportSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *CookiesModel) SetEmoji(emoji bool) {
	m.emoji = emoji
}

func (m *CookiesModel) SetWarnBytes(w int) {
	m.warnBytes = w
	m.compute()
}

func (m CookiesModel) visibleLines() int {
	statsH := 7
	if statsH > m.height-6 {
		statsH = m.height - 6
	}
	if statsH < 5 {
		statsH = 5
	}
	h := m.height - statsH - 4
	if h < 1 {
		h = 1
	}
	return h
}

func (m *CookiesModel) ensureVisible() {
	sel := m.selection[CookiesSectionList]
	scrollY := m.scrollPos[CookiesSectionList]
	visible := m.visibleLines()
	if sel < scrollY {
		m.scrollPos[CookiesSectionList] = sel
	} else if sel >= scrollY+visible {
		m.scrollPos[CookiesSectionList] = sel - visible + 1
	}
}

func (m CookiesModel) Update(msg tea.Msg) (CookiesModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			if m.selection[CookiesSectionList] < len(m.cookieIdxs)-1 {
				m.selection[CookiesSectionList]++
				m.ensureVisible()
			}
		case "k", "up":
			if m.selection[CookiesSectionList] > 0 {
				m.selection[CookiesSectionList]--
				m.ensureVisible()
			}
		case "pgdown":
			m.selection[CookiesSectionList] += m.visibleLines()
			if m.selection[CookiesSectionList] >= len(m.cookieIdxs) {
				m.selection[CookiesSectionList] = len(m.cookieIdxs) - 1
			}
			if m.selection[CookiesSectionList] < 0 {
				m.selection[CookiesSectionList] = 0
			}
			m.ensureVisible()
		case "pgup":
			m.selection[CookiesSectionList] -= m.visibleLines()
			if m.selection[CookiesSectionList] < 0 {
				m.selection[CookiesSectionList] = 0
			}
			m.ensureVisible()
		case "g":
			m.selection[CookiesSectionList] = 0
			m.scrollPos[CookiesSectionList] = 0
		case "G":
			if len(m.cookieIdxs) > 0 {
				m.selection[CookiesSectionList] = len(m.cookieIdxs) - 1
				m.ensureVisible()
			}
		case "left", "h":
			if m.hScroll > 0 {
				m.hScroll -= 10
				if m.hScroll < 0 {
					m.hScroll = 0
				}
			}
		case "right", "l":
			m.hScroll += 10
		}
	}
	return m, nil
}

func (m CookiesModel) Selected() *har.EntryDetails {
	if m.active != CookiesSectionList || len(m.cookieIdxs) == 0 {
		return nil
	}
	sel := m.selection[CookiesSectionList]
	if sel < 0 || sel >= len(m.cookieIdxs) {
		return nil
	}
	idx := m.cookieIdxs[sel]
	if idx >= 0 && idx < len(m.entries) {
		return m.entries[idx]
	}
	return nil
}

func (m CookiesModel) SelectedRaw() *har.Node {
	if m.active != CookiesSectionList || len(m.cookieIdxs) == 0 {
		return nil
	}
	sel := m.selection[CookiesSectionList]
	if sel < 0 || sel >= len(m.cookieIdxs) {
		return nil
	}
	idx := m.cookieIdxs[sel]
	if idx >= 0 && idx < len(m.rawEntries) {
		return m.rawEntries[idx]
	}
	return nil
}

func (m CookiesModel) buildBox(lines []string, w, h int, active bool) string {
	content := strings.Join(lines, "\n")
	borderColor := lipgloss.Color(m.theme.GetFg())
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(w - 2).
		Height(h - 2)
	return style.Render(content)
}

func (m CookiesModel) View() string {
	if len(m.entries) == 0 {
		return "No entries"
	}
	titleStyle := m.theme.GetStyle("title")
	valueStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(m.theme.GetFg()))
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(m.theme.GetWarn()))

	boxW := m.width

	// Stats pane
	var statsLines []string
	statsLines = append(statsLines, titleStyle.Render(" Cookie Statistics "))
	statsLines = append(statsLines, "")
	totalEntries := len(m.entries)
	withCookies := len(m.cookieIdxs)
	overCount := 0
	for _, v := range m.oversized {
		if v {
			overCount++
		}
	}
	statsLines = append(statsLines, valueStyle.Render(fmt.Sprintf("  Requests with cookies: %d / %d", withCookies, totalEntries)))
	statsLines = append(statsLines, valueStyle.Render(fmt.Sprintf("  Oversized (>%d bytes): %d requests", m.warnBytes, overCount)))
	statsH := 7
	if statsH > m.height-6 {
		statsH = m.height - 6
	}
	if statsH < 5 {
		statsH = 5
	}
	statsBox := m.buildBox(statsLines, boxW, statsH, false)

	// List pane
	var listLines []string
	listLines = append(listLines, titleStyle.Render(" Requests with Cookies "))
	if len(m.cookieIdxs) == 0 {
		listLines = append(listLines, "")
		listLines = append(listLines, valueStyle.Render("  No cookies found"))
	} else {
		visible := m.visibleLines()
		scrollY := m.scrollPos[CookiesSectionList]
		total := len(m.cookieIdxs)
		if scrollY > total-visible {
			scrollY = total - visible
			if scrollY < 0 {
				scrollY = 0
			}
			m.scrollPos[CookiesSectionList] = scrollY
		}
		end := scrollY + visible
		scrollChars := buildScrollChars(total, scrollY, visible)

		// Compute content width for horizontal scrolling
		contentW := boxW - 4
		if contentW < 10 {
			contentW = 10
		}
		dataAreaW := contentW - 2 // leave space for vscroll char + space
		if dataAreaW < 5 {
			dataAreaW = 5
		}

		// Compute max total width (prefix + url) across visible set? easier: use all
		// Scroll only the URL portion
		prefixCols := 2 + 2 + 1 + 4 + 1 // indent + icon + space + method(>=4) + space
		maxTotal := 0
		for _, idx := range m.cookieIdxs {
			e := m.entries[idx]
			if len([]rune(e.URLPath)) > maxTotal {
				maxTotal = len([]rune(e.URLPath))
			}
		}
		urlAreaW := dataAreaW - prefixCols
		if urlAreaW < 5 {
			urlAreaW = 5
		}
		if m.hScroll > maxTotal-urlAreaW {
			m.hScroll = maxTotal - urlAreaW
			if m.hScroll < 0 {
				m.hScroll = 0
			}
		}

		// Horizontal scrollbar at top of pane
		trackStyle, thumbStyle := hScrollbarStyles(m.theme)
		hbar := renderHScrollbarWithArrows(urlAreaW, maxTotal, m.hScroll, trackStyle, thumbStyle)
		if hbar != "" {
			listLines = append(listLines, strings.Repeat(" ", prefixCols)+hbar)
		} else {
			listLines = append(listLines, "")
		}

		for i := scrollY; i < end; i++ {
			idx := m.cookieIdxs[i]
			e := m.entries[idx]
			icon := padToWidth(" ", 2)
			if m.oversized[idx] {
				if m.emoji {
					icon = padToWidth("🔺", 2)
				} else {
					icon = warnStyle.Render(padToWidth("⚠", 2))
				}
			}
			methodStr := e.Method
			if len(methodStr) < 4 {
				methodStr = methodStr + strings.Repeat(" ", 4-len(methodStr))
			}
			prefix := "  " + icon + " " + methodStr + " "
			urlRunes := []rune(e.URLPath)
			start := m.hScroll
			if start > len(urlRunes) {
				start = len(urlRunes)
			}
			endc := start + urlAreaW
			if endc > len(urlRunes) {
				endc = len(urlRunes)
			}
			visibleURL := string(urlRunes[start:endc])
			if len([]rune(visibleURL)) < urlAreaW {
				visibleURL += strings.Repeat(" ", urlAreaW-len([]rune(visibleURL)))
			}
			line := prefix + visibleURL
			if m.active == CookiesSectionList && i == m.selection[CookiesSectionList] {
				line = lipgloss.NewStyle().Background(lipgloss.Color(m.theme.GetSelectionBg())).Foreground(lipgloss.Color(m.theme.GetFg())).Render(line)
			}
			sc := " "
			if i-scrollY < len(scrollChars) {
				sc = scrollChars[i-scrollY]
			}
			listLines = append(listLines, sc+" "+line)
		}
	}
	listBox := m.buildBox(listLines, boxW, m.height-statsH, true)

	return lipgloss.JoinVertical(lipgloss.Left, statsBox, listBox)
}
