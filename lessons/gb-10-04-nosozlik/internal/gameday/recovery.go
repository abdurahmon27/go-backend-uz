// Package gameday — nosozlikdan keyingi hisobotni qabul qilish qoidasi.
package gameday

import "github.com/abdurahmon27/bozor/internal/loadtest"

// RecoveryError — TASK.md: avval BaselineError bilan toʻliqlik va generatorni,
// keyin r.All.P99 <= maxP99MS boʻlishini tekshiring. Chegaralar musbat boʻlsin.
func RecoveryError(r loadtest.Report, maxP99MS, maxLagMS float64) error {
	return nil
}
