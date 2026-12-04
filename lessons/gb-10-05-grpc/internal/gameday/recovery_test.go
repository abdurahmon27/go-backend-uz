package gameday

import (
	"github.com/abdurahmon27/bozor/internal/loadtest"
	"testing"
)

func TestRecoveryTask(t *testing.T) {
	good := loadtest.Report{Scheduled: 400, Completed: 400, Success: 400,
		All: loadtest.Quantiles{N: 400, P99: 8}, Lag: loadtest.Quantiles{Max: 2}}
	for _, tc := range []struct {
		name     string
		change   func(*loadtest.Report)
		p99, lag float64
		bad      bool
	}{
		{"normal", func(*loadtest.Report) {}, 10, 5, false},
		{"chegara teng", func(*loadtest.Report) {}, 8, 2, false},
		{"sekin", func(r *loadtest.Report) { r.All.P99 = 11 }, 10, 5, true},
		{"rad", func(r *loadtest.Report) { r.Success--; r.Rejected++ }, 10, 5, true},
		{"xato", func(r *loadtest.Report) { r.Success--; r.Errors++ }, 10, 5, true},
		{"boshqa status", func(r *loadtest.Report) { r.Success--; r.Other++ }, 10, 5, true},
		{"yoqolgan", func(r *loadtest.Report) { r.Completed-- }, 10, 5, true},
		{"bosh", func(r *loadtest.Report) { *r = loadtest.Report{} }, 10, 5, true},
		{"generator", func(r *loadtest.Report) { r.Lag.Max = 6 }, 10, 5, true},
		{"nol chegara", func(*loadtest.Report) {}, 0, 5, true},
		{"manfiy lag", func(*loadtest.Report) {}, 10, -1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := good
			tc.change(&r)
			if err := RecoveryError(r, tc.p99, tc.lag); (err != nil) != tc.bad {
				t.Errorf("Tiklanish qoidasi: %s uchun xato=%v boʻlishi kerak; hozir %v. TASK.md shartlarini tekshiring", tc.name, tc.bad, err)
			}
		})
	}
}
