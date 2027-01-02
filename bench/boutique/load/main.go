package main

import (
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"

	"microservice/pkg/load"
)

var productIDs = []string{
	"OLJCESPC7Z",
	"66VCHSJNUP",
	"1YMWWN1N4O",
	"L9ECAV7KIM",
	"2ZYFJ3GM2N",
	"0PUK6V6EV0",
	"LS4PSXUNUM",
	"9SIQT8TOJO",
	"6E92ZMYYFZ",
}

type config struct {
	duration    time.Duration
	concurrency int
	interval    time.Duration
	frontend    string
	users       int
	catalogSize int
}

func main() {
	cfg := parseFlags()
	client := load.NewClient(cfg.concurrency)
	rngs := make([]*rand.Rand, cfg.concurrency)
	for i := 0; i < cfg.concurrency; i++ {
		rngs[i] = rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
	}

	fmt.Printf("    target   frontend=%s\n", cfg.frontend)
	fmt.Printf("    config   duration=%s  concurrency=%d  users=%d\n", cfg.duration, cfg.concurrency, cfg.users)
	load.PrintHeader()

	fail := load.Run(load.Options{
		Duration:    cfg.duration,
		Concurrency: cfg.concurrency,
		Interval:    cfg.interval,
	}, func(id int) error {
		return issue(client, cfg, rngs[id])
	})
	if fail > 0 {
		os.Exit(1)
	}
}

func parseFlags() config {
	var cfg config
	flag.DurationVar(&cfg.duration, "duration", 30*time.Second, "benchmark duration")
	flag.IntVar(&cfg.concurrency, "concurrency", 1, "number of concurrent workers")
	flag.DurationVar(&cfg.interval, "interval", time.Second, "progress print interval")
	flag.StringVar(&cfg.frontend, "frontend", "", "frontend host:port")
	flag.IntVar(&cfg.users, "users", 100, "number of simulated users")
	flag.IntVar(&cfg.catalogSize, "catalog-size", 10, "home catalog size")
	flag.Parse()
	if cfg.frontend == "" {
		fmt.Fprintln(os.Stderr, "frontend is required")
		os.Exit(1)
	}
	if cfg.concurrency <= 0 {
		cfg.concurrency = 1
	}
	if cfg.interval <= 0 {
		cfg.interval = time.Second
	}
	if cfg.users <= 0 {
		cfg.users = 1
	}
	if cfg.catalogSize <= 0 {
		cfg.catalogSize = 10
	}
	return cfg
}

func issue(client *http.Client, cfg config, rng *rand.Rand) error {
	user := fmt.Sprintf("user%d", rng.Intn(cfg.users)+1)
	product := productIDs[rng.Intn(len(productIDs))]
	coin := rng.Intn(17)
	switch {
	case coin < 10:
		return load.PostJSON(client, cfg.frontend, "ro_browse_product", map[string]string{"product_id": product})
	case coin < 13:
		return load.PostJSON(client, cfg.frontend, "add_to_cart", map[string]any{
			"user_id":    user,
			"product_id": product,
			"quantity":   1,
		})
	case coin < 15:
		return load.PostJSON(client, cfg.frontend, "ro_view_cart", map[string]string{"user_id": user})
	case coin < 16:
		return load.PostJSON(client, cfg.frontend, "ro_home", map[string]any{
			"user_id":      user,
			"catalog_size": cfg.catalogSize,
		})
	default:
		return load.PostJSON(client, cfg.frontend, "checkout", map[string]any{
			"user_id":       user,
			"user_currency": "USD",
			"address": map[string]any{
				"street_address": "1600 Amphitheatre Parkway",
				"city":           "Mountain View",
				"state":          "CA",
				"country":        "United States",
				"zip_code":       94043,
			},
			"email": "someone@example.com",
			"credit_card": map[string]any{
				"card_number":      "4111111111111111",
				"card_type":        "visa",
				"expiration_month": 12,
				"expiration_year":  2030,
			},
		})
	}
}
