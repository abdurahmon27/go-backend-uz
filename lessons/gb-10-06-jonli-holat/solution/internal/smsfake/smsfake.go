// Package smsfake — soxta SMS provayderi (GB-9.02): yuklama ostida yiqiladigan servis, retry'ni sinash uchun.
//
// Bir vaqtda koʻpi bilan Capacity ta soʻrovni bajaradi (har biri Work vaqt oladi); band paytda kelgan soʻrovga
// darhol 503 qaytaradi (load shedding: navbatga qoʻymaydi). Down rejimida hamma soʻrovga 503 (servis yiqilgan).
// text boʻsh boʻlsa — 422: bu soʻrovni qayta yuborish foydasiz.
// Har 100 ms ichida nechta soʻrov kelganini sanaydi (Hits): retry storm'ni shu bilan oʻlchaymiz.
package smsfake

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Bucket — Hits sanaydigan oraliq.
const Bucket = 100 * time.Millisecond

// Server — soxta provayder. New bilan yarating.
type Server struct {
	slots chan struct{} // bir vaqtda bajarilayotgan soʻrovlar: sigʻim = Capacity
	work  time.Duration
	down  atomic.Bool
	start time.Time

	mu   sync.Mutex
	hits []int // hits[i] — [i·100 ms, (i+1)·100 ms) oraligʻida kelgan soʻrovlar
	sent atomic.Int64
}

// New — bir vaqtda capacity ta soʻrovni bajaradigan provayder; bitta SMS work vaqt oladi.
func New(capacity int, work time.Duration) *Server {
	return &Server{slots: make(chan struct{}, capacity), work: work, start: time.Now()}
}

// SetDown — true: servis yiqilgan, hamma soʻrovga 503.
func (s *Server) SetDown(down bool) { s.down.Store(down) }

// Reset hisoblagichlarni nolga qaytaradi va vaqtni shu lahzadan sanaydi.
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits = nil
	s.start = time.Now()
	s.sent.Store(0)
}

// Hits — har 100 ms oraligʻida kelgan soʻrovlar soni (nusxa).
func (s *Server) Hits() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int(nil), s.hits...)
}

// Sent — muvaffaqiyatli yuborilgan SMS'lar.
func (s *Server) Sent() int64 { return s.sent.Load() }

func (s *Server) count() {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := int(time.Since(s.start) / Bucket)
	for len(s.hits) <= i {
		s.hits = append(s.hits, 0)
	}
	s.hits[i]++
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/sms" {
		http.NotFound(w, r)
		return
	}
	s.count()
	if s.down.Load() {
		http.Error(w, "servis vaqtincha ishlamayapti", http.StatusServiceUnavailable)
		return
	}
	var m struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&m); err != nil || m.Text == "" {
		http.Error(w, "text boʻsh", http.StatusUnprocessableEntity)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "band", http.StatusServiceUnavailable) // sigʻim toʻla: kutdirmaydi, darhol rad etadi
		return
	}
	time.Sleep(s.work) // provayder SMS'ni operatorga uzatadi
	s.sent.Add(1)
	w.WriteHeader(http.StatusAccepted)
}
