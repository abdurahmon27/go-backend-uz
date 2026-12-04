package gameday

import (
	"fmt"
	"github.com/abdurahmon27/bozor/internal/loadtest"
)

// RecoveryError — chegaralar, toʻliqlik, status, lag, soʻng p99.
func RecoveryError(r loadtest.Report, maxP99MS, maxLagMS float64) error {
	if !(maxP99MS > 0 && maxLagMS > 0) {
		return fmt.Errorf("chegaralar musbat boʻlsin")
	}
	if err := loadtest.BaselineError(r, maxLagMS); err != nil {
		return err
	}
	if r.All.P99 > maxP99MS {
		return fmt.Errorf("p99 %.3f ms, ruxsat %.3f ms", r.All.P99, maxP99MS)
	}
	return nil
}
