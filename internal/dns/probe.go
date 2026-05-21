package dns

import (
	"context"
	"sort"
	"sync"
	"time"
)

// ProbeSummary aggregates parallel probe results.
type ProbeSummary struct {
	Results       []ProbeResult
	Consensus     string
	Propagated    bool
	MismatchCount int
	QueriedAt     time.Time
}

// ProbeAll queries all default servers in parallel.
func ProbeAll(ctx context.Context, domain string, recordType RecordType, queryTimeout time.Duration) ProbeSummary {
	if queryTimeout <= 0 {
		queryTimeout = 4 * time.Second
	}

	servers := DefaultServers
	results := make([]ProbeResult, len(servers))
	var wg sync.WaitGroup

	for i, server := range servers {
		wg.Add(1)
		go func(idx int, srv DNSServer) {
			defer wg.Done()
			results[idx] = Query(ctx, srv, domain, recordType, queryTimeout)
		}(i, server)
	}

	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		if results[i].Server.Region == results[j].Server.Region {
			return results[i].Server.IP < results[j].Server.IP
		}
		return results[i].Server.Region < results[j].Server.Region
	})

	consensus, propagated, mismatchCount := AnalyzePropagation(results)
	return ProbeSummary{
		Results:       results,
		Consensus:     consensus,
		Propagated:    propagated,
		MismatchCount: mismatchCount,
		QueriedAt:     time.Now(),
	}
}

// NewProbeContext creates a context with a global probe timeout.
func NewProbeContext(parent context.Context, globalTimeout time.Duration) (context.Context, context.CancelFunc) {
	if globalTimeout <= 0 {
		globalTimeout = 6 * time.Second
	}
	return context.WithTimeout(parent, globalTimeout)
}
