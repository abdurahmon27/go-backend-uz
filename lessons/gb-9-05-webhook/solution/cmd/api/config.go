package main

// Sozlama (GB-8.01). Kod hamma muhitda bir xil; muhitga qarab oʻzgaradigan narsa (port, baza manzili, kalitlar)
// tashqaridan keladi: muhit oʻzgaruvchilari va flag'lardan (Twelve-Factor App, III. Config).
// Ustunlik: flag > muhit oʻzgaruvchisi > standart qiymat. Hammasi ishga tushishda BIR MARTA tekshiriladi:
// biror qiymat notoʻgʻri boʻlsa server hech narsa ochmaydi, hamma xatolarni sanab, 1 kodi bilan chiqadi.
//
//	HOST          -host   qaysi manzilda tinglash: IP yoki localhost; boʻsh — hamma manzillarda (standart)
//	PORT          -port   HTTP port, 1–65535 (standart 8765)
//	DATABASE_URL  —       Postgres manzili. SECRET: ichida parol bor. Faqat muhitdan, flag emas:
//	                      buyruq qatori (ps, /proc/PID/cmdline) shu kompyuterdagi hamma foydalanuvchiga koʻrinadi.
//	TRUSTED_PROXY —       GB-8.08: ishonchli proksi (Caddy) tarmogʻi, CIDR: «172.30.80.0/24». Shu tarmoqdan kelgan
//	                      ulanishda mijoz IP'si X-Forwarded-For'dan olinadi (realip.go). Boʻsh — sarlavhaga ishonilmaydi.
//	TOLOV_WEBHOOK_SECRET — GB-9.05: toʻlov provayderi webhook'larining secret'i, "whsec_…". SECRET. Rotatsiya paytida
//	                      ikkitasi, boʻshliq bilan: yangisi va eskisi. Boʻsh — POST /webhooks/payments hammasini rad etadi.
//
// Qiymatlar: .env.example (gitda) → nusxasi .env (gitda emas, .gitignore).

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"

	"github.com/abdurahmon27/bozor/internal/webhook"
)

// config — serverning ishga tushish sozlamalari.
type config struct {
	host         string // GB-8.01 vazifasi: "" — hamma manzillar, "127.0.0.1" — faqat shu kompyuter
	port         int
	databaseURL  string       // secret: ichida parol bor
	trustedProxy netip.Prefix // GB-8.08: boʻsh (IsValid false) — X-Forwarded-For'ga ishonilmaydi
	tolovSecrets [][]byte     // GB-9.05: secret; log'ga chiqmaydi (LogValue'da faqat soni)
}

// envOr — key qoʻyilgan boʻlsa uning qiymati (boʻsh boʻlsa ham), qoʻyilmagan boʻlsa def.
// «PORT=» (boʻsh) — xato sozlama: u standart qiymatga jim almashmaydi, tekshiruvda ushlanadi.
func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

// loadConfig — args (os.Args[1:]) va muhitdan config. Hamma xato bitta error'da (errors.Join), har biri alohida qatorda.
// flag.ContinueOnError: notoʻgʻri flag'da Parse dasturni toʻxtatmaydi, xato qaytaradi (testlar uchun ham).
func loadConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	host := fs.String("host", envOr("HOST", ""), "tinglash manzili: IP yoki localhost, boʻsh — hammasi (muhitda: HOST)")
	port := fs.String("port", envOr("PORT", "8765"), "HTTP port (muhitda: PORT)")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	var errs []error
	if *host != "" && *host != "localhost" && net.ParseIP(*host) == nil {
		errs = append(errs, fmt.Errorf("host %q: IP manzil yoki localhost kerak (HOST yoki -host)", *host))
	}
	n, err := strconv.Atoi(*port)
	if err != nil || n < 1 || n > 65535 {
		errs = append(errs, fmt.Errorf("port %q: 1–65535 oraligʻidagi butun son kerak", *port))
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		errs = append(errs, errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang"))
	}
	var proxy netip.Prefix
	if v := os.Getenv("TRUSTED_PROXY"); v != "" {
		proxy, err = netip.ParsePrefix(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("TRUSTED_PROXY %q: tarmoq CIDR koʻrinishida kerak (masalan 172.30.80.0/24)", v))
		}
	}
	var tolov [][]byte
	if v := os.Getenv("TOLOV_WEBHOOK_SECRET"); v != "" {
		tolov, err = webhook.ParseSecrets(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("TOLOV_WEBHOOK_SECRET: %w", err)) // xato matnida secret yoʻq
		}
	}
	if len(errs) > 0 {
		return config{}, errors.Join(errs...)
	}
	return config{host: *host, port: n, databaseURL: db, trustedProxy: proxy.Masked(), tolovSecrets: tolov}, nil
}

// addr — http.Server'ning Addr maydoni: host boʻsh boʻlsa ":8765" (hamma manzillar), aks holda "127.0.0.1:8765".
// net.JoinHostPort IPv6 manzilni qavsga oladi: "::1" → "[::1]:8765".
func (c config) addr() string {
	return net.JoinHostPort(c.host, strconv.Itoa(c.port))
}

// String — config'ning log'dagi koʻrinishi. fmt'ning %v, %+v va %s'i shu metodni chaqiradi (GB-2.07).
// Bazadan faqat host va baza nomi: foydalanuvchi, parol va ?parametrlar chiqmaydi (OWASP Logging Cheat Sheet:
// «Database connection strings» log'ga toʻgʻridan-toʻgʻri yozilmaydi). %#v String'ni chaqirmaydi: config'ni %#v bilan yozmang.
func (c config) String() string {
	return fmt.Sprintf("addr=%s db=%s", c.addr(), c.dbHost())
}

// dbHost — bazadan log'ga chiqadigan yagona qism: host:port/baza. Foydalanuvchi, parol, ?parametrlar — yoʻq.
func (c config) dbHost() string {
	if u, err := url.Parse(c.databaseURL); err == nil && u.Host != "" {
		return u.Host + u.Path
	}
	return "[yashirin]"
}

// LogValue — config'ning slog'dagi koʻrinishi (GB-8.02; slog.LogValuer). slog String()'ni chaqirmaydi:
// JSON handler qiymatni json.Marshal qiladi, kichik harfli maydonlar esa JSON'ga chiqmaydi → "config":{}.
// LogValue bor boʻlsa, handler shu metod qaytargan qiymatni yozadi: guruh, ichida faqat addr va db.
func (c config) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("addr", c.addr()),
		slog.String("db", c.dbHost()),
	}
	if c.trustedProxy.IsValid() {
		attrs = append(attrs, slog.String("trusted_proxy", c.trustedProxy.String()))
	}
	// GB-9.05: secret'ning oʻzi emas, faqat nechta yuklangani: rotatsiyada 2 boʻlishi kerak.
	attrs = append(attrs, slog.Int("tolov_secrets", len(c.tolovSecrets)))
	return slog.GroupValue(attrs...)
}
