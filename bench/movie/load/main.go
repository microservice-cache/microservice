package main

import (
	"bufio"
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

type analysis struct {
	users  int
	movies int
	titles []string
}

type config struct {
	duration     time.Duration
	concurrency  int
	writeRatio   int
	interval     time.Duration
	analysisFile string
	frontend     string
	page         string
}

func main() {
	cfg := parseFlags()
	info, err := readAnalysis(cfg.analysisFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read analysis file: %v\n", err)
		os.Exit(1)
	}

	client := load.NewClient(cfg.concurrency)
	rngs := make([]*rand.Rand, cfg.concurrency)
	for i := 0; i < cfg.concurrency; i++ {
		rngs[i] = rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
	}

	fmt.Printf("    target   frontend=%s  page=%s\n", cfg.frontend, cfg.page)
	fmt.Printf("    config   duration=%s  concurrency=%d  write=%d%%  users=%d  movies=%d\n",
		cfg.duration, cfg.concurrency, cfg.writeRatio, info.users, info.movies)
	load.PrintHeader()

	fail := load.Run(load.Options{
		Duration:    cfg.duration,
		Concurrency: cfg.concurrency,
		Interval:    cfg.interval,
	}, func(id int) error {
		return issue(client, cfg, rngs[id], info)
	})
	if fail > 0 {
		os.Exit(1)
	}
}

func parseFlags() config {
	var cfg config
	flag.DurationVar(&cfg.duration, "duration", 30*time.Second, "benchmark duration")
	flag.IntVar(&cfg.concurrency, "concurrency", 8, "number of concurrent workers")
	flag.IntVar(&cfg.writeRatio, "write-ratio", 10, "percent of compose requests")
	flag.DurationVar(&cfg.interval, "interval", time.Second, "progress print interval")
	flag.StringVar(&cfg.analysisFile, "analysis-file", "bench/movie/data/analysis.txt", "movie analysis file")
	flag.StringVar(&cfg.frontend, "frontend", "", "frontend host:port")
	flag.StringVar(&cfg.page, "page", "", "page host:port")
	flag.Parse()
	if cfg.frontend == "" || cfg.page == "" {
		fmt.Fprintln(os.Stderr, "frontend and page are required")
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

func readAnalysis(path string) (analysis, error) {
	f, err := os.Open(path)
	if err != nil {
		return analysis{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var info analysis
	lineNo := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineNo++
		switch lineNo {
		case 1:
			info.users, err = parseHeader(line, "Users:")
		case 2:
			info.movies, err = parseHeader(line, "Movies:")
		case 3, 4:
			continue
		default:
			parts := strings.SplitN(line, "|", 2)
			if len(parts) != 2 {
				return analysis{}, fmt.Errorf("invalid analysis line: %s", line)
			}
			info.titles = append(info.titles, strings.TrimSpace(parts[1]))
		}
		if err != nil {
			return analysis{}, err
		}
	}
	if err := scanner.Err(); err != nil {
		return analysis{}, err
	}
	if info.users <= 0 || info.movies <= 0 || len(info.titles) != info.movies {
		return analysis{}, fmt.Errorf("invalid analysis file %s", path)
	}
	return info, nil
}

func parseHeader(line, prefix string) (int, error) {
	if !strings.HasPrefix(line, prefix) {
		return 0, fmt.Errorf("expected %s header, got %s", prefix, line)
	}
	return strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, prefix)))
}

func issue(client *http.Client, cfg config, rng *rand.Rand, info analysis) error {
	movieIdx := rng.Intn(info.movies)
	if rng.Intn(100) >= cfg.writeRatio {
		return load.PostJSON(client, cfg.page, "ro_read_page", map[string]string{
			"movie_id": strconv.Itoa(movieIdx),
		})
	}
	userIdx := rng.Intn(info.users)
	return load.PostJSON(client, cfg.frontend, "compose", map[string]any{
		"username": fmt.Sprintf("username%d", userIdx),
		"password": fmt.Sprintf("password%d", userIdx),
		"title":    info.titles[movieIdx],
		"rating":   rng.Intn(5) + 1,
		"text":     fmt.Sprintf("review-%d", rng.Int63()),
	})
}
