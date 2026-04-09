package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Messages
type tickMsg time.Time
type portsMsg struct {
	ports []Port
	err   error
}
type killDoneMsg struct {
	pid int
	err error
}

// Styles
var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213")).Padding(0, 1)
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("244"))
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("57")).Foreground(lipgloss.Color("230"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	errStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	confirmStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true)
)

type mode int

const (
	modeNormal mode = iota
	modeFilter
	modeConfirm
)

type model struct {
	ports      []Port
	filtered   []Port
	cursor     int
	width      int
	height     int
	filter     textinput.Model
	mode       mode
	paused     bool
	status     string
	statusErr  bool
	killTarget Port
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "filter port or process..."
	ti.Prompt = "/ "
	ti.CharLimit = 64
	return model{filter: ti}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(fetchPortsCmd(), tickCmd())
}

func tickCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func fetchPortsCmd() tea.Cmd {
	return func() tea.Msg {
		p, err := ListPorts()
		return portsMsg{ports: p, err: err}
	}
}

func killCmd(pid int) tea.Cmd {
	return func() tea.Msg {
		err := KillPID(pid, 2*time.Second)
		return killDoneMsg{pid: pid, err: err}
	}
}

func (m *model) applyFilter() {
	q := strings.TrimSpace(m.filter.Value())
	out := make([]Port, 0, len(m.ports))
	for _, p := range m.ports {
		if p.Matches(q) {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].Proto < out[j].Proto
	})
	m.filtered = out
	if m.cursor >= len(out) {
		m.cursor = len(out) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		if m.paused {
			return m, tickCmd()
		}
		return m, tea.Batch(fetchPortsCmd(), tickCmd())

	case portsMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			m.statusErr = true
			return m, nil
		}
		m.ports = msg.ports
		m.applyFilter()
		if !m.statusErr {
			m.status = fmt.Sprintf("%d ports", len(m.ports))
		}
		return m, nil

	case killDoneMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("kill %d failed: %v", msg.pid, msg.err)
			m.statusErr = true
		} else {
			m.status = fmt.Sprintf("killed pid %d", msg.pid)
			m.statusErr = false
		}
		return m, fetchPortsCmd()

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.mode == modeConfirm {
		switch msg.String() {
		case "y", "Y":
			m.mode = modeNormal
			m.status = fmt.Sprintf("killing pid %d...", m.killTarget.PID)
			return m, killCmd(m.killTarget.PID)
		case "n", "N", "esc", "ctrl+c":
			m.mode = modeNormal
			m.status = "kill cancelled"
			return m, nil
		}
		return m, nil
	}

	if m.mode == modeFilter {
		switch msg.String() {
		case "enter", "esc":
			m.mode = modeNormal
			m.filter.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.applyFilter()
		return m, cmd
	}

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
	case "/":
		m.mode = modeFilter
		m.filter.Focus()
		return m, textinput.Blink
	case "esc":
		m.filter.SetValue("")
		m.applyFilter()
	case "p":
		m.paused = !m.paused
		if m.paused {
			m.status = "refresh paused"
		} else {
			m.status = "refresh resumed"
		}
	case "r":
		return m, fetchPortsCmd()
	case "k", "x":
		if len(m.filtered) == 0 {
			return m, nil
		}
		m.killTarget = m.filtered[m.cursor]
		if m.killTarget.PID <= 1 {
			m.status = "cannot kill unknown or protected PID"
			m.statusErr = true
			return m, nil
		}
		m.mode = modeConfirm
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	title := titleStyle.Render("dibbler — port hunter")
	pauseIndicator := ""
	if m.paused {
		pauseIndicator = dimStyle.Render(" [paused]")
	}
	b.WriteString(title + pauseIndicator + "\n\n")

	header := fmt.Sprintf("  %-4s %-5s  %-20s  %6s  %s", "PROTO", "PORT", "ADDRESS", "PID", "PROCESS")
	b.WriteString(headerStyle.Render(header) + "\n")

	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("  (no ports)") + "\n")
	}
	maxRows := 20
	if m.height > 10 {
		maxRows = m.height - 8
	}
	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := start + maxRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}
	for i := start; i < end; i++ {
		row := "  " + m.filtered[i].String()
		if i == m.cursor {
			row = selectedStyle.Render("> " + m.filtered[i].String())
		}
		b.WriteString(row + "\n")
	}

	b.WriteString("\n")
	if m.mode == modeFilter {
		b.WriteString(m.filter.View() + "\n")
	} else if m.mode == modeConfirm {
		msg := fmt.Sprintf("kill %s pid %d (%s:%d)?  [y/N]",
			m.killTarget.Process, m.killTarget.PID, m.killTarget.Proto, m.killTarget.Port)
		b.WriteString(confirmStyle.Render(msg) + "\n")
	} else {
		b.WriteString(dimStyle.Render("↑/↓ or j nav · / filter · k kill · p pause · r refresh · q quit") + "\n")
	}

	if m.status != "" {
		style := okStyle
		if m.statusErr {
			style = errStyle
		}
		b.WriteString(style.Render(m.status) + "\n")
	}
	return b.String()
}
