package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/scout-app/workers/apifootball"
)

// tuiEntry is one selectable row in the league picker.
type tuiEntry struct {
	config   apifootball.LeagueConfig
	group    string
	selected bool
}

// catalog lists every importable league in display order.
var catalog = []tuiEntry{
	// ── Brasil ────────────────────────────────────────────────────────────────
	{apifootball.BrasileiraoSerieA, "Brasil", false},
	{apifootball.CopaDoBrasil, "Brasil", false},
	// ── CONMEBOL ──────────────────────────────────────────────────────────────
	{apifootball.Libertadores, "CONMEBOL", false},
	{apifootball.SulAmericana, "CONMEBOL", false},
	// ── UEFA ──────────────────────────────────────────────────────────────────
	{apifootball.UCL, "UEFA", false},
	{apifootball.UEL, "UEFA", false},
	{apifootball.UECL, "UEFA", false},
	// ── Inglaterra ────────────────────────────────────────────────────────────
	{apifootball.PremierLeague, "Inglaterra", false},
	{apifootball.Championship, "Inglaterra", false},
	{apifootball.FACup, "Inglaterra", false},
	// ── Itália ────────────────────────────────────────────────────────────────
	{apifootball.SerieA, "Itália", false},
	{apifootball.SerieB, "Itália", false},
	{apifootball.CoppaItalia, "Itália", false},
	// ── CONCACAF ──────────────────────────────────────────────────────────────
	{apifootball.CONCACAFChampions, "CONCACAF", false}, // id=16
	// ── AFC ───────────────────────────────────────────────────────────────────
	{apifootball.AFCChampionsElite, "AFC", false}, // id=17
	{apifootball.AFCChampions2, "AFC", false},     // id=18
	// ── CAF ───────────────────────────────────────────────────────────────────
	{apifootball.CAFChampions, "CAF", false},
	// ── Internacional ─────────────────────────────────────────────────────────
	{apifootball.WorldCup2026, "Internacional", false},
}

// ANSI helpers
const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiGreen  = "\033[32m"
	ansiCyan   = "\033[36m"
	ansiYellow = "\033[33m"
	ansiClearL = "\r\033[K" // clear current line
)

// selectLeagues launches an interactive checkbox list in the terminal.
// Returns the chosen LeagueConfig slice or an error if cancelled.
func selectLeagues() ([]apifootball.LeagueConfig, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("não é um terminal interativo — use --leagues=ID,ID")
	}

	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("raw mode: %w", err)
	}
	defer term.Restore(fd, old)

	entries := make([]tuiEntry, len(catalog))
	copy(entries, catalog)

	cursor := 0
	var errMsg string
	var linesDrawn int
	firstDraw := true

	fmt.Print("\033[?25l")         // hide cursor
	defer fmt.Print("\033[?25h\n") // show cursor on exit

	drawLine := func(s string) {
		fmt.Print(ansiClearL + s + "\r\n")
		linesDrawn++
	}

	redraw := func() {
		if !firstDraw {
			fmt.Printf("\033[%dA", linesDrawn) // move cursor up
		}
		firstDraw = false
		linesDrawn = 0

		drawLine(ansiBold + "  Scout" + ansiReset + ansiDim + " — selecione as ligas para importar" + ansiReset)
		drawLine("")

		group := ""
		for i, e := range entries {
			if e.group != group {
				if group != "" {
					drawLine("")
				}
				group = e.group
				drawLine(ansiDim + "  " + group + ansiReset)
			}

			arrow := "  "
			if i == cursor {
				arrow = ansiCyan + " ▸" + ansiReset
			}

			box := ansiDim + "[ ]" + ansiReset
			if e.selected {
				box = ansiGreen + "[●]" + ansiReset
			}

			name := ansiDim + e.config.Name + ansiReset
			if i == cursor {
				name = ansiBold + ansiCyan + e.config.Name + ansiReset
			} else if e.selected {
				name = e.config.Name
			}

			drawLine(arrow + " " + box + " " + name)
		}

		drawLine("")
		if errMsg != "" {
			drawLine(ansiYellow + "  ⚠  " + errMsg + ansiReset)
		} else {
			drawLine(ansiDim + "  ↑↓/jk navegar  Space selecionar  Enter confirmar  q cancelar" + ansiReset)
		}
	}

	buf := make([]byte, 16)
	for {
		redraw()

		n, _ := os.Stdin.Read(buf)
		if n == 0 {
			continue
		}
		errMsg = ""
		b := buf[:n]

		switch {
		case b[0] == 3 || b[0] == 'q': // Ctrl+C or q
			clearLines(linesDrawn)
			return nil, fmt.Errorf("cancelado")

		case b[0] == ' ':
			entries[cursor].selected = !entries[cursor].selected

		case b[0] == '\r': // Enter
			var sel []apifootball.LeagueConfig
			for _, e := range entries {
				if e.selected {
					sel = append(sel, e.config)
				}
			}
			if len(sel) == 0 {
				errMsg = "selecione ao menos uma liga"
				continue
			}
			clearLines(linesDrawn)
			names := make([]string, len(sel))
			for i, s := range sel {
				names[i] = s.Name
			}
			fmt.Print(ansiClearL + ansiGreen + "  ✓ " + ansiReset + ansiBold + strings.Join(names, ", ") + ansiReset + "\r\n")
			return sel, nil

		case n >= 3 && b[0] == '\x1b' && b[1] == '[':
			switch b[2] {
			case 'A': // up arrow
				if cursor > 0 {
					cursor--
				}
			case 'B': // down arrow
				if cursor < len(entries)-1 {
					cursor++
				}
			}

		case b[0] == 'k':
			if cursor > 0 {
				cursor--
			}
		case b[0] == 'j':
			if cursor < len(entries)-1 {
				cursor++
			}
		}
	}
}

// clearLines moves the cursor up and wipes linesDrawn lines.
func clearLines(n int) {
	if n <= 0 {
		return
	}
	fmt.Printf("\033[%dA", n)
	for i := 0; i < n; i++ {
		fmt.Print(ansiClearL + "\r\n")
	}
	fmt.Printf("\033[%dA", n)
}
