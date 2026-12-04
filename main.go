package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

const width = 56 // track length, dec 1 -> dec 15 (4 columns a day)

var plane = []string{
	` __`,
	` \ \_____`,
	`=[==_____>`,
	` /_/`,
}

const nose = 9 // column of the '>' in the plane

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
	// HOWLONG_NOW=2026-12-09 previews another day and exits
	if s := os.Getenv("HOWLONG_NOW"); s != "" {
		if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
			fmt.Print(render(t.Add(12 * time.Hour)))
			return
		}
	}

	// piped somewhere? print once and exit
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		fmt.Print(render(time.Now()))
		return
	}

	// stay open and redraw whenever something changes (ctrl+c to quit).
	// checking every few seconds also means it catches up right after the mac wakes.
	last := ""
	for {
		if out := render(time.Now()); out != last {
			fmt.Print("\033[H\033[2J" + out) // clear screen, then draw
			last = out
		}
		time.Sleep(3 * time.Second)
	}
}

func render(now time.Time) string {
	start := time.Date(now.Year(), time.December, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(now.Year(), time.December, 15, 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	progress := float64(now.Sub(start)) / float64(end.Sub(start))
	progress = math.Max(0, math.Min(1, progress))
	daysLeft := max(0, int(math.Round(end.Sub(today).Hours()/24)))

	pos := int(math.Round(progress * width))
	indent := "  " + strings.Repeat(" ", nose)

	days := fmt.Sprintf("%d days", daysLeft)
	if daysLeft == 1 {
		days = "1 day"
	}

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("  " + strings.Repeat(" ", pos) + days + "\n")
	for _, line := range plane {
		b.WriteString("  " + strings.Repeat(" ", pos) + line + "\n")
	}
	b.WriteString(indent + strings.Repeat("=", pos+1) + strings.Repeat("-", width-pos) + "\n")

	pct := fmt.Sprintf("%d%%", int(math.Round(progress*100)))
	gap := width + 1 - len("dec 1") - len("dec 15") - len(pct)
	b.WriteString(indent + "dec 1" + strings.Repeat(" ", gap/2) + pct + strings.Repeat(" ", gap-gap/2) + "dec 15\n")
	b.WriteString("\n" + indent + message(daysLeft) + "\n\n")
	return b.String()
}
