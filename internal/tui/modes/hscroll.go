package modes

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/harboring/harboring/internal/theme"
)

// renderHScrollbar draws a horizontal scrollbar over a window of
// [scroll, scroll+width) cells within a virtual area total wide. It returns ""
// when everything fits, so callers can render a blank row instead.
func renderHScrollbar(width, total, scroll int, trackStyle, thumbStyle lipgloss.Style) string {
	if total <= width {
		return ""
	}
	maxScroll := total - width
	if maxScroll <= 0 {
		return ""
	}
	thumbLen := width * width / total
	if thumbLen < 1 {
		thumbLen = 1
	}
	if thumbLen > width/3 {
		thumbLen = width / 3
	}
	if thumbLen < 1 {
		thumbLen = 1
	}
	thumbPos := scroll * (width - thumbLen) / maxScroll

	var sb strings.Builder
	for i := range width {
		if i >= thumbPos && i < thumbPos+thumbLen {
			sb.WriteString(thumbStyle.Render("▀"))
		} else {
			sb.WriteString(trackStyle.Render("·"))
		}
	}
	return sb.String()
}

// renderHScrollbarWithArrows draws a horizontal scrollbar with ← and → arrows
// at each end, and the thumb in the middle. The arrows indicate that the
// content can be scrolled horizontally.
func renderHScrollbarWithArrows(width, total, scroll int, trackStyle, thumbStyle lipgloss.Style) string {
	// width is the visible width for the scrollbar area (including space for arrows)
	if width <= 2 || total <= width {
		return ""
	}
	barWidth := width - 2
	if barWidth < 3 {
		barWidth = 3
	}
	maxScroll := total - width
	if maxScroll <= 0 {
		return ""
	}

	thumbLen := barWidth * barWidth / total
	if thumbLen < 1 {
		thumbLen = 1
	}
	if thumbLen > barWidth/3 {
		thumbLen = barWidth / 3
	}
	thumbPos := scroll * (barWidth - thumbLen) / maxScroll
	if thumbPos < 0 {
		thumbPos = 0
	}
	if thumbPos > barWidth-thumbLen {
		thumbPos = barWidth - thumbLen
	}

	var sb strings.Builder
	sb.WriteString(thumbStyle.Render("◀"))
	for i := range barWidth {
		if i >= thumbPos && i < thumbPos+thumbLen {
			sb.WriteString(thumbStyle.Render("▀"))
		} else {
			sb.WriteString(trackStyle.Render("·"))
		}
	}
	sb.WriteString(thumbStyle.Render("▶"))
	return sb.String()
}

// hScrollbarStyles returns (track, thumb) styles. The thumb is kept muted so
// it reads as a scroll indicator without competing with the request text.
func hScrollbarStyles(th *theme.Engine) (lipgloss.Style, lipgloss.Style) {
	track := lipgloss.NewStyle().Foreground(lipgloss.Color(th.GetGray()))
	thumb := lipgloss.NewStyle().Foreground(lipgloss.Color(th.GetFg()))
	return track, thumb
}
