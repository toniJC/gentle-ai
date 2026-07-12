package styles

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// bipArt and agentArt hold the two halves of the welcome-screen banner
// spelling "BIP AGENT" in an ANSI-shadow block font. They are rendered
// side by side on each row so that "BIP" carries the BIP navy primary and
// "AGENT" the BIP red accent (design v2 §8 / spec R4). Both slices MUST
// have the same number of rows.
var bipArt = []string{
	"██████╗ ██╗██████╗ ",
	"██╔══██╗██║██╔══██╗",
	"██████╔╝██║██████╔╝",
	"██╔══██╗██║██╔═══╝ ",
	"██████╔╝██║██║     ",
	"╚═════╝ ╚═╝╚═╝     ",
}

var agentArt = []string{
	" █████╗  ██████╗ ███████╗███╗   ██╗████████╗",
	"██╔══██╗██╔════╝ ██╔════╝████╗  ██║╚══██╔══╝",
	"███████║██║  ███╗█████╗  ██╔██╗ ██║   ██║   ",
	"██╔══██║██║   ██║██╔══╝  ██║╚██╗██║   ██║   ",
	"██║  ██║╚██████╔╝███████╗██║ ╚████║   ██║   ",
	"╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚═══╝   ╚═╝   ",
}

// RenderLogo returns the "BIP AGENT" ASCII banner with "BIP" in the BIP navy
// primary and "AGENT" in the BIP red accent.
func RenderLogo() string {
	rows := len(bipArt)
	if rows == 0 || len(agentArt) != rows {
		return ""
	}

	navy := lipgloss.NewStyle().Foreground(ColorBIPNavyBright)
	red := lipgloss.NewStyle().Foreground(ColorBIPRed)

	var b strings.Builder
	for i := 0; i < rows; i++ {
		b.WriteString(navy.Render(bipArt[i]))
		b.WriteByte(' ')
		b.WriteString(red.Render(agentArt[i]))
		if i < rows-1 {
			b.WriteByte('\n')
		}
	}

	return b.String()
}
