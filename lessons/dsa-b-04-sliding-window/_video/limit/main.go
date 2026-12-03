package main

import (
	"fmt"
	"golang.org/x/time/rate"
	"time"
)

func main() {
	// GB-6.07: har 12 soniyada bitta token, boshlanishda 5 token.
	lim := rate.NewLimiter(rate.Every(12*time.Second), 5)
	base := time.Unix(0, 0)
	failures := []int64{}
	for i := range 6 {
		now := base
		if i == 5 {
			now = base.Add(12 * time.Second)
		}
		res := lim.ReserveN(now, 1)
		delay := res.DelayFrom(now)
		if delay > 0 {
			res.CancelAt(now)
		} else {
			failures = append(failures, int64(now.Sub(base)/time.Second))
		}
		count := 0
		for _, at := range failures {
			if int64(now.Sub(base)/time.Second)-at < 60 {
				count++
			}
		}
		if i == 4 || i == 5 {
			fmt.Printf("soniya=%d ruxsat=%t oxirgi-daqiqa=%d\n", int64(now.Sub(base)/time.Second), delay == 0, count)
		}
	}
}
