package realtime

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strings"
)

// ReadOne is deliberately a tiny subset of EventSource: this lab emits one JSON data line.
// Return the ID only after consume succeeds. A production client persists that cursor.
func ReadOne(ctx context.Context, client *http.Client, url, last string, consume func(string, string) error) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return last, err
	}
	if last != "" {
		req.Header.Set("Last-Event-ID", last)
	}
	resp, err := client.Do(req)
	if err != nil {
		return last, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return last, fmt.Errorf("HTTP holati: %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "text/event-stream" {
		return last, fmt.Errorf("Content-Type SSE emas: %s", resp.Header.Get("Content-Type"))
	}
	scan := bufio.NewScanner(resp.Body)
	var id, kind, data string
	for scan.Scan() {
		line := scan.Text()
		if line == "" && data != "" {
			if kind != "order.status" {
				return last, fmt.Errorf("event turi: %s", kind)
			}
			if err := consume(id, data); err != nil {
				return last, err
			}
			return id, nil
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimPrefix(value, " ")
		switch key {
		case "id":
			id = value
		case "event":
			kind = value
		case "data":
			data = value
		}
	}
	if err := scan.Err(); err != nil {
		return last, err
	}
	return last, fmt.Errorf("event kelmasdan ulanish uzildi")
}
