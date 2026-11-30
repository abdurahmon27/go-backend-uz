// sms — soxta SMS provayderi alohida jarayon sifatida (GB-9.02): worker'ni -sms bilan shunga ulang.
// Bir vaqtda -sigim ta soʻrov, qolganiga darhol 503; -yiqilgan — hammasiga 503 (internal/smsfake).
//
//	go run ./cmd/sms -port 8793
//	./worker -nom A -sms http://127.0.0.1:8793
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/abdurahmon27/bozor/internal/smsfake"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("sms", flag.ContinueOnError)
	port := fs.Int("port", 8793, "port (faqat 127.0.0.1)")
	capacity := fs.Int("sigim", 10, "bir vaqtda nechta soʻrov (qolganiga darhol 503)")
	work := fs.Duration("ish", 50*time.Millisecond, "bitta SMS qancha vaqt oladi")
	down := fs.Bool("yiqilgan", false, "hamma soʻrovga 503")
	if err := fs.Parse(args); err != nil {
		return err
	}
	fake := smsfake.New(*capacity, *work)
	fake.SetDown(*down)
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", *port),
		Handler:           fake,
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("soxta SMS provayderi ishga tushdi", "addr", srv.Addr, "sigim", *capacity, "yiqilgan", *down)
	return srv.ListenAndServe()
}
