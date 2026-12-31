package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type config struct {
	app          string
	duration     time.Duration
	concurrency  int
	writeRatio   int
	postSize     int
	interval     time.Duration
	analysisFile string
	composePost  string
	homeTimeline string
	userTimeline string
}

type stats struct {
	ok        atomic.Int64
	fail      atomic.Int64
	mu        sync.Mutex
	latencies []time.Duration
}

func main() {
	cfg := parseFlags()
	if cfg.app != "social" {
		fmt.Fprintf(os.Stderr, "unsupported app: %s\n", cfg.app)
		os.Exit(1)
	}

	maxUser, err := readMaxUser(cfg.analysisFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read analysis file: %v\n", err)
		os.Exit(1)
	}

	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        cfg.concurrency * 4,
			MaxIdleConnsPerHost: cfg.concurrency * 4,
			MaxConnsPerHost:     cfg.concurrency * 4,
		},
		Timeout: 30 * time.Second,
	}

	fmt.Printf("    target   compose=%s  home=%s  user=%s\n", cfg.composePost, cfg.homeTimeline, cfg.userTimeline)
	fmt.Printf("    config   duration=%s  concurrency=%d  write=%d%%\n", cfg.duration, cfg.concurrency, cfg.writeRatio)
	fmt.Printf("    %-8s %-10s %-8s %-8s %-10s %-10s %-10s\n", "time", "rps", "ok", "fail", "p50", "p95", "p99")

	samplePost := strings.Repeat("a", cfg.postSize)
	deadline := time.Now().Add(cfg.duration)
	collector := &stats{latencies: make([]time.Duration, 0, 4096)}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	start := time.Now()

	go reportLoop(collector, start, cfg.interval, stop)

	for i := 0; i < cfg.concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			for time.Now().Before(deadline) {
				began := time.Now()
				err := issueSocial(client, cfg, rng, maxUser, samplePost)
				elapsed := time.Since(began)
				if err != nil {
					collector.fail.Add(1)
					continue
				}
				collector.ok.Add(1)
				collector.mu.Lock()
				collector.latencies = append(collector.latencies, elapsed)
				collector.mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	close(stop)
	elapsed := time.Since(start)

	ok := collector.ok.Load()
	fail := collector.fail.Load()
	collector.mu.Lock()
	latencies := append([]time.Duration(nil), collector.latencies...)
	collector.mu.Unlock()
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })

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
	if fail > 0 {
		os.Exit(1)
	}
}

func reportLoop(collector *stats, start time.Time, interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var lastOK int64
	last := start
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			ok := collector.ok.Load()
			fail := collector.fail.Load()
			window := now.Sub(last).Seconds()
			rps := 0.0
			if window > 0 {
				rps = float64(ok-lastOK) / window
			}
			collector.mu.Lock()
			snapshot := append([]time.Duration(nil), collector.latencies...)
			collector.mu.Unlock()
			sort.Slice(snapshot, func(i, j int) bool { return snapshot[i] < snapshot[j] })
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

func parseFlags() config {
	var cfg config
	flag.StringVar(&cfg.app, "app", "social", "benchmark application")
	flag.DurationVar(&cfg.duration, "duration", 30*time.Second, "benchmark duration")
	flag.IntVar(&cfg.concurrency, "concurrency", 32, "number of concurrent workers")
	flag.IntVar(&cfg.writeRatio, "write-ratio", 10, "percent of compose_post requests")
	flag.IntVar(&cfg.postSize, "post-size", 100, "compose_post text size")
	flag.DurationVar(&cfg.interval, "interval", time.Second, "progress print interval")
	flag.StringVar(&cfg.analysisFile, "analysis-file", "bench/social/socfb/socfb-analysis.txt", "social graph analysis file")
	flag.StringVar(&cfg.composePost, "compose-post", "", "compose_post host:port")
	flag.StringVar(&cfg.homeTimeline, "home-timeline", "", "home_timeline host:port")
	flag.StringVar(&cfg.userTimeline, "user-timeline", "", "user_timeline host:port")
	flag.Parse()
	if cfg.composePost == "" || cfg.homeTimeline == "" || cfg.userTimeline == "" {
		fmt.Fprintln(os.Stderr, "compose-post, home-timeline, and user-timeline are required")
		os.Exit(1)
	}
	if cfg.concurrency <= 0 {
		cfg.concurrency = 1
	}
	if cfg.writeRatio < 0 {
		cfg.writeRatio = 0
	}
	if cfg.writeRatio > 100 {
		cfg.writeRatio = 100
	}
	if cfg.interval <= 0 {
		cfg.interval = time.Second
	}
	return cfg
}

func readMaxUser(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	line := strings.SplitN(string(data), "\n", 2)[0]
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid analysis header: %s", line)
	}
	return strconv.Atoi(strings.TrimSpace(parts[1]))
}

func issueSocial(client *http.Client, cfg config, rng *rand.Rand, maxUser int, samplePost string) error {
	user := fmt.Sprintf("User%d", rng.Intn(maxUser)+1)
	readTotal := 100 - cfg.writeRatio
	homeRatio := (readTotal * 2) / 3
	coin := rng.Intn(100)
	switch {
	case coin < homeRatio:
		return postJSON(client, cfg.homeTimeline, "ro_read_home_timeline", map[string]string{"user_id": user})
	case coin < homeRatio+(readTotal-homeRatio):
		return postJSON(client, cfg.userTimeline, "ro_read_user_timeline", map[string]string{"user_id": user})
	default:
		return postJSON(client, cfg.composePost, "compose_post", map[string]string{
			"creator_id": user,
			"text":       samplePost,
		})
	}
}

func postJSON(client *http.Client, addr, method string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := "http://" + strings.TrimPrefix(strings.TrimPrefix(addr, "http://"), "https://") + "/" + method
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %s", url, resp.Status)
	}
	return nil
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
