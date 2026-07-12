package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type phase int

const (
	phaseFocus phase = iota
	phaseShortBreak
	phaseLongBreak
)

func (p phase) String() string {
	switch p {
	case phaseFocus:
		return "Focus"
	case phaseShortBreak:
		return "Short Break"
	default:
		return "Long Break"
	}
}

type config struct {
	focus         time.Duration
	shortBreak    time.Duration
	longBreak     time.Duration
	sessionsUntil int // focus sessions before a long break
}

type tickMsg time.Time

type model struct {
	cfg       config
	phase     phase
	remaining time.Duration
	running   bool
	completed int // completed focus sessions
	progress  progress.Model
	width     int
}

func newModel(cfg config) model {
	prog := progress.New(
		progress.WithGradient("#FF5F87", "#FFAF87"),
		progress.WithoutPercentage(),
	)
	return model{
		cfg:       cfg,
		phase:     phaseFocus,
		remaining: cfg.focus,
		progress:  prog,
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) phaseDuration(p phase) time.Duration {
	switch p {
	case phaseFocus:
		return m.cfg.focus
	case phaseShortBreak:
		return m.cfg.shortBreak
	default:
		return m.cfg.longBreak
	}
}

// nextPhase advances the cycle, counting the current focus session as done
// when it ended naturally or was skipped.
func (m *model) nextPhase() {
	if m.phase == phaseFocus {
		m.completed++
		if m.completed%m.cfg.sessionsUntil == 0 {
			m.phase = phaseLongBreak
		} else {
			m.phase = phaseShortBreak
		}
	} else {
		m.phase = phaseFocus
	}
	m.remaining = m.phaseDuration(m.phase)
}

func fmtDuration(d time.Duration) string {
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

// notify sends a desktop notification and plays a freedesktop theme sound.
// Both are best-effort: missing tools are silently ignored.
func notify(title, body, icon, sound string) tea.Cmd {
	return func() tea.Msg {
		if path, err := exec.LookPath("notify-send"); err == nil {
			exec.Command(path,
				"--app-name=Pomodoro",
				"--icon="+icon,
				"--urgency=normal",
				"--expire-time=10000",
				"--hint=string:sound-name:"+sound,
				title, body,
			).Run()
		}
		if path, err := exec.LookPath("paplay"); err == nil {
			file := "/usr/share/sounds/freedesktop/stereo/" + sound + ".oga"
			if _, err := os.Stat(file); err == nil {
				exec.Command(path, file).Run()
			}
		}
		return nil
	}
}

// tomatoRow renders cycle progress for notification bodies, e.g. "🍅🍅⚪⚪".
func (m model) tomatoRow() string {
	done := m.completed % m.cfg.sessionsUntil
	if done == 0 && m.completed > 0 {
		done = m.cfg.sessionsUntil
	}
	return strings.Repeat("🍅", done) + strings.Repeat("⚪", m.cfg.sessionsUntil-done)
}

// phaseEndNotification builds the notification for a phase that just ended
// naturally. Call after nextPhase(); prev is the phase that finished.
func (m model) phaseEndNotification(prev phase) tea.Cmd {
	next := fmtDuration(m.phaseDuration(m.phase))
	if prev == phaseFocus {
		title := "🍅 Focus session complete!"
		body := fmt.Sprintf("%s\nWell done — time for a <b>%s</b> (%s).",
			m.tomatoRow(), strings.ToLower(m.phase.String()), next)
		return notify(title, body, "alarm-symbolic", "alarm-clock-elapsed")
	}
	title := "☕ Break's over"
	body := fmt.Sprintf("Back to it — <b>focus session #%d</b> (%s).\nPress space to start.",
		m.completed+1, next)
	return notify(title, body, "appointment-soon-symbolic", "complete")
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		w := msg.Width - 8
		if w > 44 {
			w = 44
		}
		if w < 10 {
			w = 10
		}
		m.progress.Width = w
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case " ", "enter":
			m.running = !m.running
			if m.running {
				return m, tick()
			}
			return m, nil
		case "s":
			m.nextPhase()
			m.running = false
			return m, nil
		case "r":
			m.remaining = m.phaseDuration(m.phase)
			m.running = false
			return m, nil
		}

	case tickMsg:
		if !m.running {
			return m, nil
		}
		m.remaining -= time.Second
		if m.remaining <= 0 {
			prev := m.phase
			m.nextPhase()
			m.running = false
			return m, m.phaseEndNotification(prev)
		}
		return m, tick()
	}
	return m, nil
}

// bigDigits renders "MM:SS" in a 5-row block font.
var digitFont = map[rune][5]string{
	'0': {"█████", "█   █", "█   █", "█   █", "█████"},
	'1': {"   █ ", "  ██ ", "   █ ", "   █ ", "  ███"},
	'2': {"█████", "    █", "█████", "█    ", "█████"},
	'3': {"█████", "    █", " ████", "    █", "█████"},
	'4': {"█   █", "█   █", "█████", "    █", "    █"},
	'5': {"█████", "█    ", "█████", "    █", "█████"},
	'6': {"█████", "█    ", "█████", "█   █", "█████"},
	'7': {"█████", "    █", "   █ ", "  █  ", "  █  "},
	'8': {"█████", "█   █", "█████", "█   █", "█████"},
	'9': {"█████", "█   █", "█████", "    █", "█████"},
	':': {"     ", "  █  ", "     ", "  █  ", "     "},
}

func bigClock(s string) string {
	var rows [5]string
	for _, r := range s {
		glyph, ok := digitFont[r]
		if !ok {
			continue
		}
		for i := range rows {
			if rows[i] != "" {
				rows[i] += "  "
			}
			rows[i] += glyph[i]
		}
	}
	return strings.Join(rows[:], "\n")
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1)

	focusBadge = titleStyle.
			Foreground(lipgloss.Color("#1A1A1A")).
			Background(lipgloss.Color("#FF5F87"))

	breakBadge = titleStyle.
			Foreground(lipgloss.Color("#1A1A1A")).
			Background(lipgloss.Color("#5FD7A7"))

	clockStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFAF87")).
			Margin(1, 0)

	pausedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#808080")).
			Italic(true)

	dotDone = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F87"))
	dotTodo = lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#5F5F87")).
			Padding(1, 3).
			Margin(1, 2)
)

func (m model) View() string {
	badge := focusBadge
	if m.phase != phaseFocus {
		badge = breakBadge
	}

	status := "press space to start"
	if m.running {
		status = "running"
	} else if m.remaining != m.phaseDuration(m.phase) {
		status = "paused"
	}

	mins := int(m.remaining.Minutes())
	secs := int(m.remaining.Seconds()) % 60
	clock := clockStyle.Render(bigClock(fmt.Sprintf("%02d:%02d", mins, secs)))

	total := m.phaseDuration(m.phase)
	pct := 1.0 - float64(m.remaining)/float64(total)

	// Session dots for the current cycle.
	var dots []string
	doneInCycle := m.completed % m.cfg.sessionsUntil
	if doneInCycle == 0 && m.completed > 0 && m.phase == phaseLongBreak {
		doneInCycle = m.cfg.sessionsUntil
	}
	for i := 0; i < m.cfg.sessionsUntil; i++ {
		if i < doneInCycle {
			dots = append(dots, dotDone.Render("●"))
		} else {
			dots = append(dots, dotTodo.Render("○"))
		}
	}
	cycle := strings.Join(dots, " ") +
		pausedStyle.Render(fmt.Sprintf("  %d completed", m.completed))

	content := lipgloss.JoinVertical(lipgloss.Center,
		badge.Render(m.phase.String()),
		clock,
		m.progress.ViewAs(pct),
		"",
		cycle,
		pausedStyle.Render(status),
		helpStyle.Render("space start/pause · s skip · r reset · q quit"),
	)

	return boxStyle.Render(content) + "\n"
}

func main() {
	focus := flag.Duration("focus", 25*time.Minute, "focus session length")
	short := flag.Duration("short", 5*time.Minute, "short break length")
	long := flag.Duration("long", 15*time.Minute, "long break length")
	sessions := flag.Int("sessions", 4, "focus sessions before a long break")
	flag.Parse()

	if *focus <= 0 || *short <= 0 || *long <= 0 || *sessions <= 0 {
		fmt.Fprintln(os.Stderr, "durations and sessions must be positive")
		os.Exit(1)
	}

	cfg := config{
		focus:         *focus,
		shortBreak:    *short,
		longBreak:     *long,
		sessionsUntil: *sessions,
	}

	if _, err := tea.NewProgram(newModel(cfg), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
