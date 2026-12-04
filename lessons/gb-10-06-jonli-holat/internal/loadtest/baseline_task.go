package loadtest

import "fmt"

// BaselineError — baseline faqat toʻliq, muvaffaqiyatli va start lag chegarasida boʻlsa qabul qilinadi.
func BaselineError(r Report, limitMS float64) error {
	if r.Scheduled <= 0 {
		return fmt.Errorf("baseline boʻsh: rejalangan soʻrov yoʻq")
	}
	if r.Completed != r.Scheduled {
		return fmt.Errorf("reja %d, tugagan %d: namuna yoʻqolgan", r.Scheduled, r.Completed)
	}
	if r.Success != r.Completed || r.Rejected != 0 || r.Errors != 0 || r.Other != 0 {
		return fmt.Errorf("barcha soʻrov muvaffaqiyatli emas: 2xx=%d 503=%d xato=%d boshqa=%d", r.Success, r.Rejected, r.Errors, r.Other)
	}
	if r.Lag.Max > limitMS {
		return fmt.Errorf("generator start lag %.3f ms, ruxsat %.3f ms", r.Lag.Max, limitMS)
	}
	return nil
}
