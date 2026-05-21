# Corporate DNS Propagation Tracker

TUI multi-pannello in Go per verificare la propagazione DNS globale interrogando in parallelo decine di resolver pubblici internazionali.

## Funzionalità

- Input dominio e tipo record (`A`, `AAAA`, `CNAME`, `TXT`, `MX`)
- Interrogazione parallela di ~24 resolver DNS globali (USA, Europa, Asia, Oceania, Sud America, Africa/Middle East)
- Tabella risultati per regione con stato `OK`, `Diverso`, `Errore`
- Banner **Propagazione Completata** quando tutti i resolver concordano
- Auto-refresh ogni 8 secondi (configurabile)
- Interfaccia in italiano

## Requisiti

- Go 1.22+
- Terminale con supporto ANSI, larghezza minima 80 colonne
- Accesso UDP porta 53 verso resolver pubblici

## Build

```bash
go build -o dnsprop ./cmd/dnsprop
```

## Esecuzione

```bash
./dnsprop
```

### Flag opzionali

```bash
./dnsprop --domain esempio.it --type MX --interval 8s --timeout 4s --global-timeout 6s
```

| Flag | Default | Descrizione |
|------|---------|-------------|
| `--domain` | *(vuoto)* | Dominio precompilato |
| `--type` | `A` | Tipo record DNS |
| `--interval` | `8s` | Intervallo auto-refresh |
| `--timeout` | `4s` | Timeout singola query |
| `--global-timeout` | `6s` | Timeout globale probe |

## Controlli TUI

| Tasto | Azione |
|-------|--------|
| `Invio` | Avvia verifica propagazione |
| `r` | Aggiorna manualmente |
| `Tab` / `←` / `→` | Cambia tipo record |
| `q` | Esci |

## Layout

```
┌ Corporate DNS Propagation Tracker ─────────────────────────────┐
│ Dominio: esempio.it                                            │
│ Tipo record: A                                                 │
├────────────────────────────────────────────────────────────────┤
│ Regione | Provider | Resolver | Esito | Stato                  │
│ ...                                                            │
├────────────────────────────────────────────────────────────────┤
│ ✓ Propagazione Completata                                      │
└────────────────────────────────────────────────────────────────┘
```

## Resolver inclusi

Google (8.8.8.8, 8.8.4.4), Cloudflare (1.1.1.1, 1.0.0.1), Quad9, OpenDNS, Yandex, AliDNS, DNSPod, 114DNS, Neustar, Level3 e altri.

Per aggiungere resolver, modifica `DefaultServers` in [`internal/dns/servers.go`](internal/dns/servers.go).

## Test

```bash
go vet ./...
go test ./...
```

## Architettura

- `internal/dns` — motore query parallele con [miekg/dns](https://github.com/miekg/dns)
- `internal/tui` — interfaccia [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- `cmd/dnsprop` — entrypoint CLI
