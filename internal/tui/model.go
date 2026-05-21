package tui

import (
	"regexp"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/borisgattuso/dnsprop/internal/dns"
)

type appState int

const (
	stateIdle appState = iota
	stateQuerying
	stateDone
)

var domainPattern = regexp.MustCompile(`(?i)^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}\.?$`)

// Options configures the TUI at startup.
type Options struct {
	Domain        string
	RecordType    dns.RecordType
	Interval      time.Duration
	QueryTimeout  time.Duration
	GlobalTimeout time.Duration
}

// Model is the Bubble Tea application model.
type Model struct {
	domainInput  textinput.Model
	recordTypes  []dns.RecordType
	recordIndex  int
	table        table.Model
	spinner      spinner.Model
	state        appState
	opts         Options
	probeSummary dns.ProbeSummary
	errMsg       string
	width        int
	height       int
	refreshing   bool
}

// NewModel creates the initial TUI model.
func NewModel(opts Options) Model {
	if opts.Interval <= 0 {
		opts.Interval = 8 * time.Second
	}
	if opts.QueryTimeout <= 0 {
		opts.QueryTimeout = 4 * time.Second
	}
	if opts.GlobalTimeout <= 0 {
		opts.GlobalTimeout = 6 * time.Second
	}
	if opts.RecordType == "" {
		opts.RecordType = dns.RecordA
	}

	ti := textinput.New()
	ti.Placeholder = "esempio.it"
	ti.CharLimit = 253
	ti.Width = 40
	ti.Prompt = "Dominio: "
	ti.Focus()
	if opts.Domain != "" {
		ti.SetValue(opts.Domain)
	}

	columns := []table.Column{
		{Title: "Regione", Width: 18},
		{Title: "Provider", Width: 16},
		{Title: "Resolver", Width: 16},
		{Title: "Esito", Width: 34},
		{Title: "Stato", Width: 10},
	}
	tbl := table.New(
		table.WithColumns(columns),
		table.WithFocused(false),
		table.WithHeight(12),
	)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FBBF24"))

	return Model{
		domainInput: ti,
		recordTypes: dns.SupportedRecordTypes,
		recordIndex: recordTypeIndex(opts.RecordType),
		table:       tbl,
		spinner:     s,
		state:       stateIdle,
		opts:        opts,
	}
}

func recordTypeIndex(rt dns.RecordType) int {
	for i, t := range dns.SupportedRecordTypes {
		if t == rt {
			return i
		}
	}
	return 0
}

func (m Model) currentRecordType() dns.RecordType {
	return m.recordTypes[m.recordIndex]
}

func (m Model) domain() string {
	return m.domainInput.Value()
}

func (m Model) validateDomain() error {
	d := m.domain()
	if d == "" {
		return errEmptyDomain
	}
	if !domainPattern.MatchString(d) {
		return errInvalidDomain
	}
	return nil
}

type domainError string

func (e domainError) Error() string { return string(e) }

var (
	errEmptyDomain   = domainError("inserisci un dominio valido")
	errInvalidDomain = domainError("dominio non valido")
)

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tea.Tick(m.opts.Interval, func(t time.Time) tea.Msg {
			return tickMsg(t)
		}),
	)
}
