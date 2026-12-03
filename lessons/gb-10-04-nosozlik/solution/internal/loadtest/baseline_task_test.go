package loadtest

import (
	"encoding/json"
	"os"
	"testing"
)

func TestBaselineError(t *testing.T) {
	good := Report{Scheduled: 100, Completed: 100, Success: 100, Lag: Quantiles{Max: 2}}
	cases := []struct {
		name string
		edit func(*Report)
	}{
		{"yoʻqolgan soʻrov", func(r *Report) { r.Completed-- }},
		{"503 rad", func(r *Report) { r.Success--; r.Rejected++ }},
		{"tarmoq xatosi", func(r *Report) { r.Success--; r.Errors++ }},
		{"boshqa status", func(r *Report) { r.Success--; r.Other++ }},
		{"boʻsh yugurish", func(r *Report) { r.Scheduled = 0; r.Completed = 0; r.Success = 0 }},
		{"kech qolgan generator", func(r *Report) { r.Lag.Max = 11 }},
		{"mos kelmagan muvaffaqiyat soni", func(r *Report) { r.Success-- }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := good
			c.edit(&r)
			if err := BaselineError(r, 10); err == nil || err.Error() == "" {
				t.Errorf("%s: baseline qabul qilinmasligi kerak; sababli xato qaytaring", c.name)
			}
		})
	}
	if err := BaselineError(good, 10); err != nil {
		t.Errorf("toʻliq baseline qabul qilinsin: %v", err)
	}
	good.Lag.Max = 10
	if err := BaselineError(good, 10); err != nil {
		t.Errorf("limitga teng kechikish ruxsat etilgan: %v", err)
	}
}

// Tekshirilgan real baselinega ham shu siyosat qoʻllanadi.
func TestRecordedBaseline(t *testing.T) {
	data, err := os.ReadFile("testdata/baseline.json")
	if err != nil {
		t.Fatalf("baseline dalili oʻqilmadi: %v", err)
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatalf("baseline JSON buzilgan: %v", err)
	}
	if err := BaselineError(r, 10); err != nil {
		t.Fatalf("saqlangan toʻliq baseline qabul qilinsin: %v", err)
	}
	if err := BaselineError(r, 1); err == nil || err.Error() == "" {
		t.Error("haqiqiy generator start lag limitdan katta: baseline sababli xato bilan rad etilsin")
	}
}
