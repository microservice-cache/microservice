package main

import (
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"microservice/pkg/load"
)

type config struct {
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

func main() {
	cfg := parseFlags()
	maxUser, err := readMaxUser(cfg.analysisFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read analysis file: %v\n", err)
		os.Exit(1)
	}

	client := load.NewClient(cfg.concurrency)
	samplePost := strings.Repeat("a", cfg.postSize)
	rngs := make([]*rand.Rand, cfg.concurrency)
	for i := 0; i < cfg.concurrency; i++ {
		rngs[i] = rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
	}

	fmt.Printf("    target   compose=%s  home=%s  user=%s\n", cfg.composePost, cfg.homeTimeline, cfg.userTimeline)
	fmt.Printf("    config   duration=%s  concurrency=%d  write=%d%%\n", cfg.duration, cfg.concurrency, cfg.writeRatio)
	load.PrintHeader()

	fail := load.Run(load.Options{
		Duration:    cfg.duration,
		Concurrency: cfg.concurrency,
		Interval:    cfg.interval,
	}, func(id int) error {
		return issue(client, cfg, rngs[id], maxUser, samplePost)
	})
	if fail > 0 {
		os.Exit(1)
	}
}

func parseFlags() config {
	var cfg config
	flag.DurationVar(&cfg.duration, "duration", 30*time.Second, "benchmark duration")
	flag.IntVar(&cfg.concurrency, "concurrency", 8, "number of concurrent workers")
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

func issue(client *http.Client, cfg config, rng *rand.Rand, maxUser int, samplePost string) error {
	user := fmt.Sprintf("User%d", rng.Intn(maxUser)+1)
	readTotal := 100 - cfg.writeRatio
	homeRatio := (readTotal * 2) / 3
	coin := rng.Intn(100)
	switch {
	case coin < homeRatio:
		return load.PostJSON(client, cfg.homeTimeline, "ro_read_home_timeline", map[string]string{"user_id": user})
	case coin < homeRatio+(readTotal-homeRatio):
		return load.PostJSON(client, cfg.userTimeline, "ro_read_user_timeline", map[string]string{"user_id": user})
	default:
		return load.PostJSON(client, cfg.composePost, "compose_post", map[string]string{
			"creator_id": user,
			"text":       samplePost,
		})
	}
}
