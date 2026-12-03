package webhook

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Laboratoriya secret'lari: base64 ichida «LAB-ONLY-fake-…» matni. Haqiqiy tizimda secret tasodifiy baytlar.
var (
	testA = []byte("LAB-ONLY-fake-test-secret-A-0001")
	testB = []byte("LAB-ONLY-fake-test-secret-B-0002")
	t0    = time.Unix(1_800_000_000, 0)
	body  = []byte("{\n  \"type\": \"payment.succeeded\",\n  \"data\": {\n    \"order_id\": 42,\n    \"amount\": 6000000\n  }\n}\n")
)

func signed(secrets [][]byte, id string, at time.Time, b []byte) http.Header {
	h := http.Header{}
	SetHeaders(h, secrets, id, at, b)
	return h
}

func TestVerifyOK(t *testing.T) {
	h := signed([][]byte{testA}, "tolov_1", t0, body)
	if err := Verify([][]byte{testA}, h, body, t0.Add(10*time.Second)); err != nil {
		t.Fatalf("toʻgʻri imzo rad etildi: %v", err)
	}
	if !strings.HasPrefix(h.Get(HeaderSignature), "v1,") || len(h.Get(HeaderSignature)) != 3+44 {
		t.Fatalf("imzo %q: v1, + 44 belgili base64 kutilgan", h.Get(HeaderSignature))
	}
}

func TestVerifyTampered(t *testing.T) {
	h := signed([][]byte{testA}, "tolov_1", t0, body)
	cases := map[string]func(http.Header, []byte) (http.Header, []byte){
		"body'da bitta bayt": func(h http.Header, b []byte) (http.Header, []byte) {
			return h, []byte(strings.Replace(string(b), "6000000", "6000001", 1))
		},
		"boshqa id": func(h http.Header, b []byte) (http.Header, []byte) {
			h = h.Clone()
			h.Set(HeaderID, "tolov_2")
			return h, b
		},
		"boshqa timestamp": func(h http.Header, b []byte) (http.Header, []byte) {
			h = h.Clone()
			h.Set(HeaderTimestamp, strconv.FormatInt(t0.Unix()+1, 10))
			return h, b
		},
		"boshqa secret": func(h http.Header, b []byte) (http.Header, []byte) {
			return signed([][]byte{testB}, "tolov_1", t0, b), b
		},
		"imzo yoʻq": func(h http.Header, b []byte) (http.Header, []byte) {
			h = h.Clone()
			h.Del(HeaderSignature)
			return h, b
		},
		"v2 versiya": func(h http.Header, b []byte) (http.Header, []byte) {
			h = h.Clone()
			h.Set(HeaderSignature, strings.Replace(h.Get(HeaderSignature), "v1,", "v2,", 1))
			return h, b
		},
	}
	for name, change := range cases {
		h2, b2 := change(h, body)
		if err := Verify([][]byte{testA}, h2, b2, t0); !errors.Is(err, ErrSignature) {
			t.Errorf("%s: Verify = %v, kutilgan ErrSignature", name, err)
		}
	}
}

// Xom body oʻrniga JSON'ni oʻqib, qayta kodlash: baytlar boshqa, imzo mos emas (videodagi xato).
func TestReencodedBodyFails(t *testing.T) {
	h := signed([][]byte{testA}, "tolov_1", t0, body)
	var v map[string]any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(v)
	if err := Verify([][]byte{testA}, h, again, t0); !errors.Is(err, ErrSignature) {
		t.Fatalf("qayta kodlangan body (%s): Verify = %v, kutilgan ErrSignature", again, err)
	}
}

func TestWindow(t *testing.T) {
	h := signed([][]byte{testA}, "tolov_1", t0, body)
	for _, d := range []time.Duration{-Tolerance, Tolerance, time.Second} {
		if err := Verify([][]byte{testA}, h, body, t0.Add(d)); err != nil {
			t.Errorf("farq %v: Verify = %v, kutilgan nil", d, err)
		}
	}
	for _, d := range []time.Duration{Tolerance + time.Second, -Tolerance - time.Second, 6 * time.Minute} {
		if err := Verify([][]byte{testA}, h, body, t0.Add(d)); !errors.Is(err, ErrTooOld) {
			t.Errorf("farq %v: Verify = %v, kutilgan ErrTooOld", d, err)
		}
	}
	h.Set(HeaderTimestamp, "ertaga")
	if err := Verify([][]byte{testA}, h, body, t0); !errors.Is(err, ErrMissing) {
		t.Errorf("timestamp son emas: Verify = %v, kutilgan ErrMissing", err)
	}
}

// Rotatsiya: yuboruvchi ikki secret bilan imzolaydi; qabul qiluvchi qaysi birini bilsa ham qabul qiladi.
// Qabul qiluvchida ham ikki secret boʻlishi mumkin (yangisi va eskisi).
func TestRotation(t *testing.T) {
	both := signed([][]byte{testA, testB}, "evt_9", t0, body)
	if n := len(strings.Fields(both.Get(HeaderSignature))); n != 2 {
		t.Fatalf("ikki secret → %d imzo, kutilgan 2", n)
	}
	for _, keys := range [][][]byte{{testA}, {testB}, {testB, testA}} {
		if err := Verify(keys, both, body, t0); err != nil {
			t.Errorf("%d secret bilan: %v", len(keys), err)
		}
	}
	onlyA := signed([][]byte{testA}, "evt_9", t0, body)
	if err := Verify([][]byte{testB, testA}, onlyA, body, t0); err != nil {
		t.Errorf("qabul qiluvchida yangi+eski, yuboruvchi eskisi bilan: %v", err)
	}
	if err := Verify(nil, onlyA, body, t0); !errors.Is(err, ErrSignature) {
		t.Errorf("secret'siz qabul qiluvchi: %v, kutilgan ErrSignature (yopiq holat)", err)
	}
}

func TestParseSecrets(t *testing.T) {
	keys, err := ParseSecrets("whsec_TEFCLU9OTFktZmFrZS10ZXN0LXNlY3JldC1BLTAwMDE= whsec_TEFCLU9OTFktZmFrZS10ZXN0LXNlY3JldC1CLTAwMDI=")
	if err != nil || len(keys) != 2 || string(keys[0]) != string(testA) || string(keys[1]) != string(testB) {
		t.Fatalf("ParseSecrets = %q, %v", keys, err)
	}
	for _, bad := range []string{"", "TEFCLU9OTFk=", "whsec_!!!", "whsec_c2hvcnQ="} {
		if _, err := ParseSecrets(bad); err == nil {
			t.Errorf("ParseSecrets(%q): xato kutilgan", bad)
		}
	}
}
