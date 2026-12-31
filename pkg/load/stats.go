package load

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Stats struct {
	ok        atomic.Int64
	fail      atomic.Int64
	mu        sync.Mutex
	latencies []time.Duration
}

func NewStats() *Stats {
	return &Stats{latencies: make([]time.Duration, 0, 4096)}
}

func (s *Stats) Record(err error, elapsed time.Duration) {
	if err != nil {
		s.fail.Add(1)
		return
	}
	s.ok.Add(1)
	s.mu.Lock()
	s.latencies = append(s.latencies, elapsed)
	s.mu.Unlock()
}

func (s *Stats) snapshot() (ok, fail int64, latencies []time.Duration) {
	ok = s.ok.Load()
	fail = s.fail.Load()
	s.mu.Lock()
	latencies = append([]time.Duration(nil), s.latencies...)
	s.mu.Unlock()
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	return ok, fail, latencies
}

func PrintHeader() {
	fmt.Printf("    %-8s %-10s %-8s %-8s %-10s %-10s %-10s\n", "time", "rps", "ok", "fail", "p50", "p95", "p99")
}

func ReportLoop(stats *Stats, start time.Time, interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var lastOK int64
	last := start
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			ok, fail, snapshot := stats.snapshot()
			window := now.Sub(last).Seconds()
			rps := 0.0
			if window > 0 {
				rps = float64(ok-lastOK) / window
			}
			fmt.Printf("    %-8s %-10.1f %-8d %-8d %-10s %-10s %-10s\n",
				now.Sub(start).Truncate(time.Second),
				rps,
				ok,
				fail,
				formatLatency(percentile(snapshot, 50)),
				formatLatency(percentile(snapshot, 95)),
				formatLatency(percentile(snapshot, 99)),
			)
			lastOK = ok
			last = now
		}
	}
}

func PrintSummary(stats *Stats, elapsed time.Duration) int64 {
	ok, fail, latencies := stats.snapshot()
	fmt.Printf("\n    summary\n")
	fmt.Printf("    %-12s %s\n", "duration", elapsed.Truncate(time.Millisecond))
	fmt.Printf("    %-12s %d\n", "ok", ok)
	fmt.Printf("    %-12s %d\n", "fail", fail)
	if elapsed > 0 {
		fmt.Printf("    %-12s %.1f\n", "rps", float64(ok)/elapsed.Seconds())
	}
	if len(latencies) > 0 {
		fmt.Printf("    %-12s %s\n", "p50", formatLatency(percentile(latencies, 50)))
		fmt.Printf("    %-12s %s\n", "p95", formatLatency(percentile(latencies, 95)))
		fmt.Printf("    %-12s %s\n", "p99", formatLatency(percentile(latencies, 99)))
	}
	return fail
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := (len(sorted)*p + 99) / 100
	if idx <= 0 {
		idx = 1
	}
	if idx > len(sorted) {
		idx = len(sorted)
	}
	return sorted[idx-1]
}

func formatLatency(d time.Duration) string {
	if d == 0 {
		return "-"
	}
	return d.Truncate(10 * time.Microsecond).String()
}
