package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	dayW     = 4         // columns per day on the track
	trackW   = 13 * dayW // dec 1 -> dec 14
	frames   = 30        // fly-in animation frames
	frameDur = 30 * time.Millisecond
)

// nose of the plane is the last char of the fuselage row
var plane = []string{
	` __`,
	` \ \_____`,
	`=[==_____>`,
	` /_/`,
}

const noseCol = 9

var (
	pink   = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	dim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	gold   = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true)
	white  = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Bold(true)
	big    = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	saying = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Italic(true)
)

type tick struct{}

type model struct {
	target   float64 // real progress, 0..1
	cur      float64 // animated progress
	frame    int
	daysLeft int
}

func (m model) Init() tea.Cmd { return next() }

func next() tea.Cmd {
	return tea.Tick(frameDur, func(time.Time) tea.Msg { return tick{} })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tick:
		m.frame++
		t := float64(m.frame) / frames
		m.cur = m.target * (1 - math.Pow(1-t, 3)) // ease out
		if m.frame >= frames {
			m.cur = m.target
			return m, tea.Quit
		}
		return m, next()
	case tea.KeyMsg, tea.InterruptMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() string {
	pos := int(math.Round(m.cur * trackW))
	pad := strings.Repeat(" ", noseCol) // room for the plane at dec 1
	var b strings.Builder
	b.WriteString("\n")

	// plane
	for _, line := range plane {
		b.WriteString("  " + strings.Repeat(" ", pos) + white.Render(line) + "\n")
	}

	// track
	var track strings.Builder
	for c := 0; c <= trackW; c++ {
		gone := c <= pos
		switch {
		case c == trackW:
			track.WriteString(gold.Render("★"))
		case c%dayW == 0 && gone:
			track.WriteString(pink.Render("●"))
		case c%dayW == 0:
			track.WriteString(dim.Render("○"))
		case gone:
			track.WriteString(pink.Render("═"))
		default:
			track.WriteString(dim.Render("┄"))
		}
	}
	b.WriteString("  " + pad + track.String() + "\n")

	// how close we are
	pct := fmt.Sprintf("%d%%", int(math.Round(m.cur*100)))
	left, right := "dec 1", "dec 14"
	gap := trackW + 1 - len(left) - len(right) - len(pct)
	l := gap / 2
	b.WriteString("  " + pad + dim.Render(left) + strings.Repeat(" ", l) + pink.Render(pct) +
		strings.Repeat(" ", gap-l) + dim.Render(right) + "\n\n")

	// countdown
	count, suffix := fmt.Sprintf("%d days", m.daysLeft), "  till we're back"
	switch m.daysLeft {
	case 0:
		count, suffix = "we're back", ""
	case 1:
		count = "1 day"
	}
	b.WriteString("  " + pad + big.Render(count) + dim.Render(suffix) + "\n")
	b.WriteString("  " + pad + saying.Render(message(m.daysLeft)) + "\n\n")
	return b.String()
}

func message(d int) string {
	switch {
	case d > 10:
		return "not even close, calm tf down"
	case d == 10:
		return "10 days, lfg"
	case d >= 8:
		return "a stupid long time"
	case d == 7:
		return "a week is a stupid amount of time"
	case d >= 4:
		return "wtv"
	case d == 3:
		return "few days"
	case d == 2:
		return "alright idek if i wanna see you"
	case d == 1:
		return "dont hmu"
	default:
		return "fuck"
	}
}

func main() {
	now := time.Now()
	// HOWLONG_NOW=2026-12-09 lets you preview another day
	if s := os.Getenv("HOWLONG_NOW"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
			now = t.Add(12 * time.Hour)
		}
	}

	start := time.Date(now.Year(), time.December, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(now.Year(), time.December, 14, 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	progress := float64(now.Sub(start)) / float64(end.Sub(start))
	progress = math.Max(0, math.Min(1, progress))
	daysLeft := max(0, int(math.Round(end.Sub(today).Hours()/24)))

	m := model{target: progress, daysLeft: daysLeft}

	// piped somewhere? skip the animation, just print it
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		m.cur = m.target
		fmt.Print(m.View())
		return
	}

	p := tea.NewProgram(m, tea.WithInput(nil))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
