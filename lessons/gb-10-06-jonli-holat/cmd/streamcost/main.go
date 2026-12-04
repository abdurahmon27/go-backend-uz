// Hold real HTTP/1.1 SSE connections until stdin closes. This process is not the measured server.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "", "loopback SSE URL")
	n := flag.Int("n", 1000, "idle ulanishlar")
	flag.Parse()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tr := &http.Transport{MaxConnsPerHost: *n, MaxIdleConnsPerHost: *n, ResponseHeaderTimeout: 20 * time.Second}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr}
	bodies := make([]io.ReadCloser, *n)
	errs := make(chan error, *n)
	var wg sync.WaitGroup
	sem := make(chan struct{}, 100)
	for i := range *n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			req, err := http.NewRequestWithContext(ctx, "GET", *url, nil)
			if err != nil {
				errs <- err
				return
			}
			res, err := client.Do(req)
			if err != nil {
				errs <- err
				return
			}
			if res.StatusCode != 200 {
				res.Body.Close()
				errs <- fmt.Errorf("status %d", res.StatusCode)
				return
			}
			bodies[i] = res.Body
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("ready %d\n", *n)
	bufio.NewScanner(os.Stdin).Scan()
	for _, body := range bodies {
		body.Close()
	}
	fmt.Println("closed")
}
