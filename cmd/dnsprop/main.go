package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/borisgattuso/dnsprop/internal/dns"
	"github.com/borisgattuso/dnsprop/internal/tui"
)

func main() {
	interval := flag.Duration("interval", 8*time.Second, "intervallo auto-refresh")
	queryTimeout := flag.Duration("timeout", 4*time.Second, "timeout per singola query DNS")
	globalTimeout := flag.Duration("global-timeout", 6*time.Second, "timeout globale probe parallelo")
	domain := flag.String("domain", "", "dominio precompilato")
	recordTypeFlag := flag.String("type", "A", "tipo record (A, AAAA, CNAME, TXT, MX)")
	flag.Parse()

	recordType, err := dns.ParseRecordType(*recordTypeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
		os.Exit(1)
	}

	opts := tui.Options{
		Domain:        *domain,
		RecordType:    recordType,
		Interval:      *interval,
		QueryTimeout:  *queryTimeout,
		GlobalTimeout: *globalTimeout,
	}

	model := tui.NewModel(opts)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Errore TUI: %v\n", err)
		os.Exit(1)
	}
}
