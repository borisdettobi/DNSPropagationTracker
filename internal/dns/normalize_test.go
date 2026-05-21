package dns

import (
	"testing"

	mdns "github.com/miekg/dns"
)

func TestNormalizeAnswers_A(t *testing.T) {
	answers := []mdns.RR{
		&mdns.A{Hdr: mdns.RR_Header{Name: "example.com."}, A: []byte{93, 184, 216, 34}},
		&mdns.A{Hdr: mdns.RR_Header{Name: "example.com."}, A: []byte{1, 1, 1, 1}},
	}
	got := NormalizeAnswers(RecordA, answers)
	want := "1.1.1.1 | 93.184.216.34"
	if got != want {
		t.Fatalf("NormalizeAnswers(A) = %q, want %q", got, want)
	}
}

func TestNormalizeAnswers_MX(t *testing.T) {
	answers := []mdns.RR{
		&mdns.MX{Hdr: mdns.RR_Header{Name: "example.com."}, Preference: 20, Mx: "mail2.example.com."},
		&mdns.MX{Hdr: mdns.RR_Header{Name: "example.com."}, Preference: 10, Mx: "mail.example.com."},
	}
	got := NormalizeAnswers(RecordMX, answers)
	want := "10 mail.example.com | 20 mail2.example.com"
	if got != want {
		t.Fatalf("NormalizeAnswers(MX) = %q, want %q", got, want)
	}
}

func TestNormalizeAnswers_TXT(t *testing.T) {
	answers := []mdns.RR{
		&mdns.TXT{Hdr: mdns.RR_Header{Name: "example.com."}, Txt: []string{"v=spf1", " include:_spf.example.com"}},
	}
	got := NormalizeAnswers(RecordTXT, answers)
	want := "v=spf1 include:_spf.example.com"
	if got != want {
		t.Fatalf("NormalizeAnswers(TXT) = %q, want %q", got, want)
	}
}

func TestAnalyzePropagation_consensus(t *testing.T) {
	results := []ProbeResult{
		{Normalized: "1.1.1.1", Server: DefaultServers[0]},
		{Normalized: "1.1.1.1", Server: DefaultServers[1]},
		{Normalized: "9.9.9.9", Server: DefaultServers[2]},
	}
	consensus, propagated, mismatch := AnalyzePropagation(results)
	if consensus != "1.1.1.1" {
		t.Fatalf("consensus = %q", consensus)
	}
	if propagated {
		t.Fatal("expected propagated=false")
	}
	if mismatch != 1 {
		t.Fatalf("mismatch = %d, want 1", mismatch)
	}
}

func TestAnalyzePropagation_complete(t *testing.T) {
	results := []ProbeResult{
		{Normalized: "NXDOMAIN", Server: DefaultServers[0]},
		{Normalized: "NXDOMAIN", Server: DefaultServers[1]},
	}
	consensus, propagated, mismatch := AnalyzePropagation(results)
	if consensus != "NXDOMAIN" {
		t.Fatalf("consensus = %q", consensus)
	}
	if !propagated {
		t.Fatal("expected propagated=true")
	}
	if mismatch != 0 {
		t.Fatalf("mismatch = %d", mismatch)
	}
}

func TestAnalyzePropagation_withErrors(t *testing.T) {
	results := []ProbeResult{
		{Normalized: "1.1.1.1", Server: DefaultServers[0]},
		{Normalized: "1.1.1.1", Server: DefaultServers[1]},
		{Error: "timeout", Server: DefaultServers[2]},
	}
	_, propagated, _ := AnalyzePropagation(results)
	if propagated {
		t.Fatal("expected propagated=false when errors present")
	}
}

func TestParseRecordType(t *testing.T) {
	rt, err := ParseRecordType("mx")
	if err != nil {
		t.Fatal(err)
	}
	if rt != RecordMX {
		t.Fatalf("got %s", rt)
	}
}

func TestRowStatus(t *testing.T) {
	ok := ProbeResult{Normalized: "1.1.1.1"}.RowStatus("1.1.1.1")
	if ok != "OK" {
		t.Fatalf("got %s", ok)
	}
	diff := ProbeResult{Normalized: "9.9.9.9"}.RowStatus("1.1.1.1")
	if diff != "Diverso" {
		t.Fatalf("got %s", diff)
	}
	errRow := ProbeResult{Error: "timeout"}.RowStatus("1.1.1.1")
	if errRow != "Errore" {
		t.Fatalf("got %s", errRow)
	}
}
