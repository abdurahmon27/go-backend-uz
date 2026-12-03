package main

import "runtime"

// stackBytes powRec'ni d chuqurlikka yangi goroutine'da yuboradi va goroutine stack'lari egallagan
// baytlar (MemStats.StackInuse) qanchaga oshganini qaytaradi. Yangi goroutine kichik stack bilan
// boshlanadi. powRec qaytgandan keyin ham stack kichraymaydi (bu faqat GC paytida boʻladi; stackJadval
// GC'ni oʻchiradi), shuning uchun oʻlchov qaytishdan keyin, goroutine hali tirik paytda olinadi.
func stackBytes(d int) int64 {
	before := stackInuse()
	ch := make(chan uint64)
	go func() {
		powRec(1, d)
		ch <- stackInuse()
	}()
	return int64(<-ch) - int64(before)
}

// stackInuse — hamma goroutine stack'lari uchun band baytlar.
func stackInuse() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.StackInuse
}
