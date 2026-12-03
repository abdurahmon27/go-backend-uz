// qaytakod — webhook'dagi eng koʻp uchraydigan xato (GB-9.05): body'ni JSON sifatida oʻqib, keyin qayta kodlab
// imzoni tekshirish. Ushlangan soʻrov (cmd/tolov -saqla) ikki yoʻl bilan tekshiriladi:
//
//  1. xom baytlar — toʻgʻri yoʻl (cmd/api/webhooks.go shunday qiladi);
//
//  2. json.Unmarshal → map → json.Marshal — baytlar boshqa: kalitlar alifbo tartibida, boʻshliq va yangi
//     qatorlarsiz. Maʼno oʻsha, baytlar boshqa — imzo mos kelmaydi.
//
//     go run ./cmd/qaytakod ushlangan.http      (TOLOV_WEBHOOK_SECRET muhitdan; ushlanganiga 5 daqiqa boʻlmasin)
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/abdurahmon27/bozor/internal/webhook"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("foydalanish: qaytakod ushlangan.http")
	}
	secrets, err := webhook.ParseSecrets(os.Getenv("TOLOV_WEBHOOK_SECRET"))
	if err != nil {
		return fmt.Errorf("TOLOV_WEBHOOK_SECRET: %w", err)
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	req, err := http.ReadRequest(bufio.NewReader(f))
	if err != nil {
		return err
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}
	now := time.Now()
	fmt.Printf("xom body, %d bayt: %s\n", len(body), result(webhook.Verify(secrets, req.Header, body, now)))

	// XATO yoʻl: avval JSON, keyin «oʻsha» body'ni qayta yasash.
	var ev map[string]any
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	again, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	fmt.Printf("json → map → json, %d bayt: %s\n", len(again), result(webhook.Verify(secrets, req.Header, again, now)))
	fmt.Printf("%s\n", again)
	return nil
}

func result(err error) string {
	if err != nil {
		return err.Error()
	}
	return "imzo mos"
}
