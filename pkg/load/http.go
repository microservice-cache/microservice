package load

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func NewClient(concurrency int) *http.Client {
	if concurrency <= 0 {
		concurrency = 1
	}
	idle := concurrency * 4
	return &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        idle,
			MaxIdleConnsPerHost: idle,
			MaxConnsPerHost:     idle,
		},
		Timeout: 30 * time.Second,
	}
}

func PostJSON(client *http.Client, addr, method string, payload any) error {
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
