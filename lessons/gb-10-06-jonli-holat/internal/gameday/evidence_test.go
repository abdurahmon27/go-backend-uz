package gameday

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/abdurahmon27/bozor/internal/loadtest"
)

// Saqlangan haqiqiy yugurishlar: TASK faqat sunʼiy Reportlarni tanimasin.
// Docker faultni test ichida takrorlamaymiz; xom dalil snapshotda qoladi.
func TestFrozenGameDayEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		bad  bool
	}{
		{"normal", false}, {"live-recovery", false}, {"recovery", false}, {"latency", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := os.ReadFile("../../natija/gameday/" + tc.name + ".json")
			if err != nil {
				t.Fatalf("saqlangan game day hisoboti oʻqilmadi: %v", err)
			}
			var r loadtest.Report
			if err := json.Unmarshal(b, &r); err != nil {
				t.Fatalf("hisobot JSONi notoʻgʻri: %v", err)
			}
			if r.Scheduled != 400 || r.Completed != 400 {
				t.Fatalf("dalil oʻzgargan: 400/400 namuna saqlanishi kerak")
			}
			if err := RecoveryError(r, 10, 100); (err != nil) != tc.bad {
				t.Errorf("Haqiqiy %s hisobotida tiklanish xatosi=%v boʻlishi kerak; hozir %v", tc.name, tc.bad, err)
			}
		})
	}
}
