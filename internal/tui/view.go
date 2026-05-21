package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#1E40AF")).
			Padding(0, 1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#334155")).
			Padding(0, 1)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#04B575"))

	warningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FBBF24"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B"))

	recordTypeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#38BDF8"))
)

func (m Model) View() string {
	if m.width > 0 && m.width < 80 {
		return "Terminale troppo piccolo: larghezza minima 80 colonne."
	}

	var b strings.Builder

	b.WriteString(titleStyle.Render(" Corporate DNS Propagation Tracker "))
	b.WriteString("\n\n")

	inputPanel := m.renderInputPanel()
	b.WriteString(panelStyle.Render(inputPanel))
	b.WriteString("\n\n")

	if m.state == stateQuerying {
		b.WriteString(warningStyle.Render(fmt.Sprintf(" %s Interrogazione resolver globali...", m.spinner.View())))
		b.WriteString("\n\n")
	}

	b.WriteString(m.table.View())
	b.WriteString("\n\n")
	b.WriteString(m.renderStatusBanner())
	b.WriteString("\n")
	b.WriteString(footerStyle.Render(" Invio: verifica | r: aggiorna | Tab/←→: tipo record | q: esci "))

	return b.String()
}

func (m Model) renderInputPanel() string {
	var b strings.Builder
	b.WriteString(m.domainInput.View())
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Tipo record: "))
	b.WriteString(recordTypeStyle.Render(string(m.currentRecordType())))
	b.WriteString(labelStyle.Render("  (← → o Tab per cambiare)"))

	if m.errMsg != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(m.errMsg))
	}

	if !m.probeSummary.QueriedAt.IsZero() {
		b.WriteString("\n")
		b.WriteString(labelStyle.Render(fmt.Sprintf("Ultimo controllo: %s", m.probeSummary.QueriedAt.Format("15:04:05"))))
	}

	return b.String()
}

func (m Model) renderStatusBanner() string {
	if m.state == stateIdle && m.probeSummary.QueriedAt.IsZero() {
		return labelStyle.Render(" Inserisci un dominio e premi Invio per avviare il controllo propagazione.")
	}

	if m.state == stateQuerying && m.probeSummary.QueriedAt.IsZero() {
		return labelStyle.Render(" Attendere il completamento della prima interrogazione...")
	}

	if m.probeSummary.Propagated {
		return successStyle.Render(" ✓ Propagazione Completata — tutti i resolver restituiscono lo stesso valore.")
	}

	consensus := m.probeSummary.Consensus
	if consensus == "" {
		consensus = "N/D"
	}

	return warningStyle.Render(fmt.Sprintf(
		" ⚠ Propagazione in corso — %d resolver non allineati | Consenso: %s",
		m.probeSummary.MismatchCount,
		truncate(consensus, 50),
	))
}
