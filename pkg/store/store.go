package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Client struct {
	base   string
	prefix string
	http   *http.Client
}

type keyRequest struct {
	Key string `json:"key"`
}

type valueResponse struct {
	Value string `json:"value"`
}

type item struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type batchSetRequest struct {
	Items []item `json:"items"`
}

type batchGetRequest struct {
	Keys []string `json:"keys"`
}

type batchGetItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Found bool   `json:"found"`
}

type batchGetResponse struct {
	Items []batchGetItem `json:"items"`
}

var (
	defaultClient *Client
	once          sync.Once
)

func Default() *Client {
	once.Do(func() {
		base := os.Getenv("STATE_ADDR")
		if base == "" {
			base = "http://127.0.0.1:80"
		}
		defaultClient = New(base, "")
	})
	return defaultClient
}

func New(base, prefix string) *Client {
	return &Client{
		base:   strings.TrimRight(base, "/"),
		prefix: prefix,
		http: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        256,
				MaxIdleConnsPerHost: 256,
				MaxConnsPerHost:     256,
			},
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) key(key string) string {
	if c.prefix == "" {
		return key
	}
	return c.prefix + ":" + key
}

func Get[T any](key string) (T, error) {
	return GetFrom[T](Default(), key)
}

func Set(key string, value any) {
	SetTo(Default(), key, value)
}

func batchGet(keys []string) []batchGetItem {
	if len(keys) == 0 {
		return nil
	}
	c := Default()
	prefixed := make([]string, len(keys))
	for i, key := range keys {
		prefixed[i] = c.key(key)
	}
	_, data := c.post("/batch/get", batchGetRequest{Keys: prefixed}, http.StatusOK)
	var resp batchGetResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		panic(err)
	}
	if len(resp.Items) != len(keys) {
		panic(fmt.Sprintf("batch get returned %d items for %d keys", len(resp.Items), len(keys)))
	}
	return resp.Items
}

func GetBulk[T any](keys []string) ([]T, error) {
	out := make([]T, 0, len(keys))
	for _, it := range batchGet(keys) {
		if !it.Found {
			return nil, fmt.Errorf("key not found")
		}
		var value T
		if err := json.Unmarshal([]byte(it.Value), &value); err != nil {
			panic(err)
		}
		out = append(out, value)
	}
	return out, nil
}

func GetBulkDefault[T any](keys []string, def T) []T {
	out := make([]T, 0, len(keys))
	for _, it := range batchGet(keys) {
		if !it.Found {
			out = append(out, def)
			continue
		}
		var value T
		if err := json.Unmarshal([]byte(it.Value), &value); err != nil {
			panic(err)
		}
		out = append(out, value)
	}
	return out
}

func SetBulk(kvs map[string]any) {
	c := Default()
	items := make([]item, 0, len(kvs))
	for key, value := range kvs {
		data, err := json.Marshal(value)
		if err != nil {
			panic(err)
		}
		items = append(items, item{Key: c.key(key), Value: string(data)})
	}
	c.post("/batch/set", batchSetRequest{Items: items}, http.StatusNoContent)
}

func GetFrom[T any](c *Client, key string) (T, error) {
	var zero T
	status, data := c.post("/get", keyRequest{Key: c.key(key)}, http.StatusOK, http.StatusNotFound)
	if status == http.StatusNotFound {
		return zero, fmt.Errorf("key not found: %s", key)
	}
	var resp valueResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		panic(err)
	}
	var value T
	if err := json.Unmarshal([]byte(resp.Value), &value); err != nil {
		panic(err)
	}
	return value, nil
}

func SetTo(c *Client, key string, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	c.post("/set", item{Key: c.key(key), Value: string(data)}, http.StatusNoContent)
}

func (c *Client) post(path string, payload any, expected ...int) (int, []byte) {
	body, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	resp, err := c.http.Post(c.base+path, "application/json", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	for _, status := range expected {
		if resp.StatusCode == status {
			return resp.StatusCode, data
		}
	}
	panic(fmt.Sprintf("state %s returned %s: %s", path, resp.Status, strings.TrimSpace(string(data))))
}
