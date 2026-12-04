package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/abdurahmon27/bozor/internal/realtime"
	"net/http"
	"os"
	"time"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:19166/orders/41/events", "SSE URL")
	last := flag.String("last", "", "saqlangan event ID")
	n := flag.Int("n", 1, "nechta event; har eventdan so'ng real TCP uziladi")
	flag.Parse()
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for range *n {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		next, err := realtime.ReadOne(ctx, client, *url, *last, func(id, data string) error { fmt.Printf("id=%s %s\n", id, data); return nil })
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		*last = next
	}
}
