package load

import (
	"sync"
	"time"
)

type Options struct {
	Duration    time.Duration
	Concurrency int
	Interval    time.Duration
}

func Normalize(opts *Options) {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 1
	}
	if opts.Interval <= 0 {
		opts.Interval = time.Second
	}
	if opts.Duration <= 0 {
		opts.Duration = 30 * time.Second
	}
}

func Run(opts Options, issue func(workerID int) error) int64 {
	Normalize(&opts)
	stats := NewStats()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	start := time.Now()
	deadline := start.Add(opts.Duration)

	go ReportLoop(stats, start, opts.Interval, stop)

	for i := 0; i < opts.Concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for time.Now().Before(deadline) {
				began := time.Now()
				err := issue(id)
				stats.Record(err, time.Since(began))
			}
		}(i)
	}
	wg.Wait()
	close(stop)
	return PrintSummary(stats, time.Since(start))
}
