package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/borisgattuso/dnsprop/internal/dns"
)

type tickMsg time.Time

type probeDoneMsg struct {
	summary dns.ProbeSummary
	err     error
}

type probeStartMsg struct{}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.table.SetHeight(max(8, msg.Height-14))
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab":
			m.recordIndex = (m.recordIndex + 1) % len(m.recordTypes)
			return m, nil
		case "shift+tab":
			m.recordIndex--
			if m.recordIndex < 0 {
				m.recordIndex = len(m.recordTypes) - 1
			}
			return m, nil
		case "left":
			if !m.domainInput.Focused() {
				m.recordIndex--
				if m.recordIndex < 0 {
					m.recordIndex = len(m.recordTypes) - 1
				}
			}
			return m, nil
		case "right":
			if !m.domainInput.Focused() {
				m.recordIndex = (m.recordIndex + 1) % len(m.recordTypes)
			}
			return m, nil
		case "enter", "r":
			if m.state == stateQuerying {
				return m, nil
			}
			if err := m.validateDomain(); err != nil {
				m.errMsg = err.Error()
				return m, nil
			}
			m.errMsg = ""
			return m, m.startProbe()
		}

	case tickMsg:
		if m.state != stateQuerying && m.domain() != "" && m.errMsg == "" {
			if err := m.validateDomain(); err == nil {
				return m, m.startProbe()
			}
		}
		return m, tea.Tick(m.opts.Interval, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})

	case probeStartMsg:
		m.state = stateQuerying
		m.refreshing = true
		m.errMsg = ""
		m.table.SetRows(loadingRows())
		return m, tea.Batch(m.spinner.Tick, m.runProbe())

	case probeDoneMsg:
		m.refreshing = false
		m.state = stateDone
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.probeSummary = msg.summary
		m.table.SetRows(buildRows(msg.summary))
		return m, nil
	}

	var cmd tea.Cmd
	m.domainInput, cmd = m.domainInput.Update(msg)
	cmds = append(cmds, cmd)

	if m.state == stateQuerying {
		var spinCmd tea.Cmd
		m.spinner, spinCmd = m.spinner.Update(msg)
		cmds = append(cmds, spinCmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) startProbe() tea.Cmd {
	return func() tea.Msg { return probeStartMsg{} }
}

func (m Model) runProbe() tea.Cmd {
	domain := m.domain()
	recordType := m.currentRecordType()
	opts := m.opts

	return func() tea.Msg {
		ctx, cancel := dns.NewProbeContext(nil, opts.GlobalTimeout)
		defer cancel()
		summary := dns.ProbeAll(ctx, domain, recordType, opts.QueryTimeout)
		return probeDoneMsg{summary: summary}
	}
}

func loadingRows() []table.Row {
	rows := make([]table.Row, len(dns.DefaultServers))
	for i, s := range dns.DefaultServers {
		rows[i] = table.Row{s.Region, s.Provider, s.IP, "...", "In corso..."}
	}
	return rows
}

func buildRows(summary dns.ProbeSummary) []table.Row {
	rows := make([]table.Row, len(summary.Results))
	for i, r := range summary.Results {
		rows[i] = table.Row{
			r.Server.Region,
			r.Server.Provider,
			r.Server.IP,
			truncate(r.FormatDisplayValue(), 40),
			r.RowStatus(summary.Consensus),
		}
	}
	return rows
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
