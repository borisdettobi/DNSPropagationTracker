package dns

import (
	"fmt"
	"sort"
	"strings"

	mdns "github.com/miekg/dns"
)

// RecordType represents a supported DNS record type for probing.
type RecordType string

const (
	RecordA     RecordType = "A"
	RecordAAAA  RecordType = "AAAA"
	RecordCNAME RecordType = "CNAME"
	RecordTXT   RecordType = "TXT"
	RecordMX    RecordType = "MX"
)

// SupportedRecordTypes lists record types selectable in the TUI.
var SupportedRecordTypes = []RecordType{
	RecordA, RecordAAAA, RecordCNAME, RecordTXT, RecordMX,
}

func (rt RecordType) DNSQType() uint16 {
	switch rt {
	case RecordA:
		return mdns.TypeA
	case RecordAAAA:
		return mdns.TypeAAAA
	case RecordCNAME:
		return mdns.TypeCNAME
	case RecordTXT:
		return mdns.TypeTXT
	case RecordMX:
		return mdns.TypeMX
	default:
		return mdns.TypeA
	}
}

func (rt RecordType) String() string {
	return string(rt)
}

// ParseRecordType parses a CLI/TUI record type string.
func ParseRecordType(s string) (RecordType, error) {
	rt := RecordType(strings.ToUpper(strings.TrimSpace(s)))
	for _, supported := range SupportedRecordTypes {
		if rt == supported {
			return rt, nil
		}
	}
	return "", fmt.Errorf("tipo record non supportato: %s", s)
}

// NormalizeAnswers converts DNS answers into a canonical comparable string.
func NormalizeAnswers(recordType RecordType, answers []mdns.RR) string {
	if len(answers) == 0 {
		return "NESSUN_RECORD"
	}

	switch recordType {
	case RecordA:
		return normalizeSimple(answers, func(rr mdns.RR) string {
			if a, ok := rr.(*mdns.A); ok {
				return a.A.String()
			}
			return ""
		})
	case RecordAAAA:
		return normalizeSimple(answers, func(rr mdns.RR) string {
			if aaaa, ok := rr.(*mdns.AAAA); ok {
				return strings.ToLower(aaaa.AAAA.String())
			}
			return ""
		})
	case RecordCNAME:
		return normalizeSimple(answers, func(rr mdns.RR) string {
			if cname, ok := rr.(*mdns.CNAME); ok {
				return strings.ToLower(strings.TrimSuffix(cname.Target, "."))
			}
			return ""
		})
	case RecordTXT:
		var values []string
		for _, rr := range answers {
			txt, ok := rr.(*mdns.TXT)
			if !ok {
				continue
			}
			values = append(values, strings.ToLower(strings.Join(txt.Txt, "")))
		}
		sort.Strings(values)
		return strings.Join(values, " | ")
	case RecordMX:
		type mxEntry struct {
			priority uint16
			host     string
		}
		var entries []mxEntry
		for _, rr := range answers {
			mx, ok := rr.(*mdns.MX)
			if !ok {
				continue
			}
			entries = append(entries, mxEntry{
				priority: mx.Preference,
				host:     strings.ToLower(strings.TrimSuffix(mx.Mx, ".")),
			})
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].priority == entries[j].priority {
				return entries[i].host < entries[j].host
			}
			return entries[i].priority < entries[j].priority
		})
		parts := make([]string, len(entries))
		for i, e := range entries {
			parts[i] = fmt.Sprintf("%d %s", e.priority, e.host)
		}
		return strings.Join(parts, " | ")
	default:
		return normalizeSimple(answers, func(rr mdns.RR) string {
			return strings.ToLower(rr.String())
		})
	}
}

func normalizeSimple(answers []mdns.RR, extract func(mdns.RR) string) string {
	var values []string
	for _, rr := range answers {
		if v := extract(rr); v != "" {
			values = append(values, v)
		}
	}
	sort.Strings(values)
	return strings.Join(values, " | ")
}

// AnalyzePropagation compares probe results and determines consensus.
func AnalyzePropagation(results []ProbeResult) (consensus string, propagated bool, mismatchCount int) {
	if len(results) == 0 {
		return "", false, 0
	}

	type bucket struct {
		count int
		value string
	}
	counts := make(map[string]int)
	var successful []string

	for _, r := range results {
		if r.Error != "" {
			continue
		}
		successful = append(successful, r.Normalized)
		counts[r.Normalized]++
	}

	if len(successful) == 0 {
		return "NESSUN_RISULTATO_VALIDO", false, len(results)
	}

	var best bucket
	for value, count := range counts {
		if count > best.count {
			best = bucket{count: count, value: value}
		}
	}

	mismatchCount = len(successful) - best.count
	propagated = mismatchCount == 0 && len(successful) == len(results)
	return best.value, propagated, mismatchCount
}
