package main

// Mijozning IP manzili Caddy ortida (GB-8.08). bozor serverda Caddy ortida ishlaydi (GB-8.06): TCP ulanishni Caddy ochadi,
// shuning uchun r.RemoteAddr — Caddy konteynerining manzili. Shu manzil boʻyicha limitByIP (GB-6.07) hamma mijozni
// bitta chelakka soladi: beshta tezkor urinish burst'ni tugatadi; keyingisi token toʻlguncha 429 oladi.
// IP cheklovi har 12 soniyada bitta token bilan toʻladi (handlers.go).
//
// Caddy mijozning haqiqiy IP'sini X-Forwarded-For sarlavhasiga yozadi. Bu sarlavhani har kim yuborishi mumkin, shuning
// uchun unga faqat ulanish ishonchli proksidan (TRUSTED_PROXY tarmogʻidan) kelganda ishonamiz va faqat OXIRGI qiymatiga:
// uni oxirgi boʻgʻin, bizning Caddy yozgan. Caddy mijozdan kelgan X-Forwarded-* qiymatlarini standart holda eʼtiborsiz
// qoldiradi (Caddy Docs, reverse_proxy: «Defaults»); MDN (X-Forwarded-For, «Security and privacy concerns»): chapdagi
// qiymatlarga ishonib boʻlmaydi. Faraz: Caddy oldida boshqa proksi yoʻq (bitta boʻgʻin). Oldida CDN boʻlsa, oxirgi
// qiymat CDN'niki boʻladi: unda CDN tarmoqlari ham ishonchli roʻyxatga kiradi va roʻyxat oʻngdan chapga, ishonchli
// manzillarni tashlab oʻqiladi (Caddy: trusted_proxies, client_ip_headers).
//
// Nega RemoteAddr almashtiriladi: ichkaridagi kod (limitByIP, logRequests) mijozni bitta joydan oʻqisin. Asl ulanish
// manzili kerak boʻlsa (masalan, tarmoq diagnostikasi), uni realIP'dan oldin oling.

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// realIP — middleware (GB-6.01 shakli), zanjirning eng tashqarisida (run): ulanish trusted tarmogʻidan kelsa,
// r.RemoteAddr'ni X-Forwarded-For'ning oxirgi qiymati bilan almashtiradi. Ichkaridagi hamma (logRequests, limitByIP)
// mijozning manzilini koʻradi. trusted boʻsh (TRUSTED_PROXY qoʻyilmagan) boʻlsa — hech narsa oʻzgarmaydi.
func realIP(trusted netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, port, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil { // net/http serveri doim «IP:port» yozadi; boshqacha boʻlsa — tegmaymiz
			next.ServeHTTP(w, r)
			return
		}
		if peer, err := netip.ParseAddr(host); err == nil && trusted.Contains(peer.Unmap()) { // boʻsh trusted — hech kimni oʻz ichiga olmaydi
			if ip, ok := lastForwarded(r.Header.Values("X-Forwarded-For")); ok {
				r = r.WithContext(r.Context()) // soʻrovning nusxasi: asl *http.Request'ni oʻzgartirmaymiz
				r.RemoteAddr = net.JoinHostPort(ip.String(), port)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// lastForwarded — X-Forwarded-For'ning eng oxirgi qiymati («mijoz, proksi1, proksi2» roʻyxatida — oxirgisi).
// Sarlavha bir necha qatorda kelsa ham, oxirgi qatorning oxirgi elementi. IP boʻlmasa — false.
func lastForwarded(values []string) (netip.Addr, bool) {
	if len(values) == 0 {
		return netip.Addr{}, false
	}
	parts := strings.Split(values[len(values)-1], ",")
	ip, err := netip.ParseAddr(strings.TrimSpace(parts[len(parts)-1]))
	if err != nil || ip.Zone() != "" { // «fe80::1%eth0» kabi zonali manzil mijozniki boʻlolmaydi
		return netip.Addr{}, false
	}
	return ip.Unmap(), true
}

// clientIP — log uchun: RemoteAddr'ning IP qismi (realIP'dan keyin — mijozniki).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
