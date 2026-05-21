package dns

import (
	"context"
	"fmt"
	"strings"
	"time"

	mdns "github.com/miekg/dns"
)

// ProbeResult holds the outcome of a single resolver query.
type ProbeResult struct {
	Server     DNSServer
	Raw        string
	Normalized string
	Error      string
	Duration   time.Duration
}

// Query performs a DNS lookup against a specific resolver IP.
func Query(ctx context.Context, server DNSServer, domain string, recordType RecordType, timeout time.Duration) ProbeResult {
	start := time.Now()
	result := ProbeResult{Server: server}

	if timeout <= 0 {
		timeout = 4 * time.Second
	}

	msg := new(mdns.Msg)
	msg.SetQuestion(mdns.Fqdn(domain), recordType.DNSQType())
	msg.RecursionDesired = true

	client := &mdns.Client{
		Net:     "udp",
		Timeout: timeout,
	}

	type exchangeResult struct {
		resp *mdns.Msg
		err  error
	}
	ch := make(chan exchangeResult, 1)
	go func() {
		resp, _, err := client.ExchangeContext(ctx, msg, server.IP+":53")
		ch <- exchangeResult{resp: resp, err: err}
	}()

	select {
	case <-ctx.Done():
		result.Error = "timeout"
		result.Duration = time.Since(start)
		return result
	case res := <-ch:
		result.Duration = time.Since(start)
		if res.err != nil {
			result.Error = res.err.Error()
			return result
		}
		if res.resp == nil {
			result.Error = "risposta vuota"
			return result
		}

		rcode := mdns.RcodeToString[res.resp.Rcode]
		if res.resp.Rcode != mdns.RcodeSuccess {
			result.Normalized = strings.ToUpper(rcode)
			result.Raw = result.Normalized
			if res.resp.Rcode == mdns.RcodeNameError {
				result.Error = ""
			} else {
				result.Error = rcode
			}
			return result
		}

		answers := res.resp.Answer
		if len(answers) == 0 {
			result.Normalized = "NESSUN_RECORD"
			result.Raw = result.Normalized
			return result
		}

		rawParts := make([]string, len(answers))
		for i, rr := range answers {
			rawParts[i] = strings.TrimSuffix(rr.String(), ".")
		}
		result.Raw = strings.Join(rawParts, " | ")
		result.Normalized = NormalizeAnswers(recordType, answers)
		return result
	}
}

// FormatDisplayValue returns a user-facing value for the results table.
func (r ProbeResult) FormatDisplayValue() string {
	if r.Error != "" {
		return fmt.Sprintf("ERRORE: %s", r.Error)
	}
	if r.Raw != "" {
		return r.Raw
	}
	return r.Normalized
}

// RowStatus returns the Italian status label for a probe row.
func (r ProbeResult) RowStatus(consensus string) string {
	if r.Error != "" {
		return "Errore"
	}
	if r.Normalized == consensus {
		return "OK"
	}
	return "Diverso"
}
