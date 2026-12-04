# GB-10.06 · SSE va WebSocket: buyurtma holati real vaqtda

**Tanlov darsi.** Buyurtma holatini uzilishdan keyin davom ettirish kerak boʻlsa bajaring; oddiy HTTP soʻrovlari yetarli boʻlsa oʻtkazish mumkin.

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor**.
Video: kanaldagi “Golang backend #79” · [yozma dars](https://haywan.uz/lab/youtube/gb#gb-10-06).
Oldingi: [GB-10.05 · gRPC](../gb-10-05-grpc). 11-modul: GB-11.01 · benchmark (kanaldagi playlistda).
Asos: [GB-7.03 · select/context](../gb-7-03-select-context), [GB-9.04 · outbox](../gb-9-04-outbox).

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Eskiroq Go kerakli toolchainni avtomatik yuklashi mumkin. `GOTOOLCHAIN=local` qoʻyilgan boʻlsa, Goʼni go.dev/dlʼdan yangilang. Ushbu dalillar `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` bilan olindi; gcc kerak emas.

Bozorning toʻliq GB-10.05 **solution** snapshoti saqlangan. Oʻzgarishlarni koʻrish:

```sh
diff -ru ../gb-10-05-grpc/solution .
```

Yangi qism: `internal/realtime`, `cmd/jonli`, `cmd/sseclient`, `cmd/streamcost`, `migrations/00015_stream_replay.sql`, `jonli.sh` va `_stream/` dalillari. `store.MarkPaid` buyurtma holati bilan `order.status` outbox eventini **bir transactionda** commit qiladi. Yetkazish simulyatori `DispatchOrder` keyingi holatni shu usulda yozadi. Har status yozuvchisi bir buyurtmaning `orders` qator qulfini oladi: shu buyurtma uchun event ID va commit tartibi mos keladi. Bu global commit tartibi kafolati emas.

`After` aynan shu buyurtmaning saqlangan eventlarini `id > cursor ORDER BY id LIMIT 64` bilan oʻqiydi. `sent_at` webhook relayga tegishli, SSE filtriga kirmaydi. `Feed` bitta buyurtmani tekshiradi; idle klientlar doimiy bazaga soʻrov yubormaydi. Handler channelni olishdan **keyin** tarixni oʻqiydi: oʻqish va kutish orasidagi commit oʻtib ketmaydi. Toʻliq 64 talik batchdan soʻng keyingi batch ham oʻqiladi.

`http.ResponseController.Flush` buferdagi baytlarni yuborishga undaydi va xatoni qaytaradi (`http.Flusher.Flush` xato qaytarmaydi). Har yozishga 5 s deadline, har 15 s `: keepalive` izohi bor. `r.Context().Done()` mijoz uzilganda handlerni tugatadi; timer toʻxtatiladi. Server butun oqimga bitta mutlaq `WriteTimeout` qoʻymaydi.

Lokal listener `127.0.0.1:19166`; **user 1 / order 41 server belgilagan fixture**. Bu tajriba internetga ochilmaydi. Haqiqiy sessiyali API oldingi snapshotda saqlangan: ommaviy SSE route ulashda sessiya, buyurtma egasi va sessiya muddati siyosati qoʻllanishi kerak. Lab identifikatorini querydan olish autentifikatsiya boʻlmaydi. Server eventni oʻqishdan oldin shu foydalanuvchi buyurtma egasi ekanini tekshiradi.

## Buyruqlar va shu mashinadagi natijalar

Har buyruq shu papkada bajariladi. `jonli.sh` toolchain va CGO sozlamasini oʻzi oʻrnatadi; namoyish uchun `solution` binarylarini quradi. Starterda faqat `ParseCursor` vazifasi ochiq: video toʻliq oqimni koʻrsatadi, siz cursor tekshiruvini mustaqil yozasiz. Docker `postgres:18-alpine`, alohida **gb1006** project/volume, DB port **16063**. `up` faqat shu bazaning seedini qayta yozadi; oldingi laboratoriya bazalariga tegmaydi.

```sh
./jonli.sh up
```
```text
tayyor: order 41, user 1
lokal SSE tayyor: 127.0.0.1:19166
```
```sh
./jonli.sh pay
```
```text
holat: tolandi
```
```sh
curl -sN --max-time 1 http://127.0.0.1:19166/orders/41/events
```
```text
retry: 1000

id: 1
event: order.status
data: {"status": "tolandi"}

```

`-s` progress/xato matnini yashiradi, `-N` chiqish buferini oʻchiradi, `--max-time 1` bir soniyadan soʻng ulanishni uzadi (kutiladigan curl exit **28**). `data:` xabar, `event:` turi, `id:` cursor, `retry:` browser qayta ulanish kutishi (ms); **boʻsh qator** xabarni tugatadi. UTF-8 matn. Browser uzoqroq ham kutishi mumkin. Curl avtomatik qayta ulanmaydi.

```sh
./jonli.sh cut
```
```text
curl uzildi: event 1 o‘qilgan
```

Bu buyruq haqiqiy curl jarayonini ochadi, event 1 ni oʻqiydi va **SIGTERM** bilan uzadi. Oʻqilgan asl baytlar `_stream/evidence/before-cut.txt`da. Mijoz yoʻq paytda:

```sh
./jonli.sh ship
```
```text
holat: yuborildi
```
```sh
./jonli.sh resume
```
```text
id=2 {"status": "yuborildi"}
```

Resume `cmd/sseclient -last 1` orqali **Last-Event-ID: 1** yuboradi; event 2 tarixdan qaytadi. Toʻlov takror kelmadi. Kichik Go klientning manbasi `internal/realtime/client.go`: `ReadOne` Scanner bilan `id`, `event`, **bitta** `data` qatorini boʻsh qatorgacha yigʻadi; muvaffaqiyatli `consume`dan keyin cursorni qaytaradi. Koʻp `data:` qatori, browserning avtomatik `retry`si va diskdagi cursor saqlash bu qisqa klientda amalga oshirilmagan. Browser EventSource oʻz reconnect ID holatini eventni parsing/dispatch qilish vaqtida yangilaydi; u biznes ishlovi muvaffaqiyatini kutmaydi. “Consume muvaffaqiyatidan keyin cursor” qoidasi shu Go klientimizga tegishli. Har eventdan soʻng tana yopiladi, keyingi chaqiruv yangi TCP ulanish ochadi (`DisableKeepAlives`). Qoʻshimcha qayta oʻqish:

```sh
./jonli.sh client
```
```text
id=1 {"status": "tolandi"}
id=2 {"status": "yuborildi"}
```

“Aynan bir marta biznes bajarilishi” kafolati yoʻq: ishlovdan soʻng, cursor saqlanishidan oldin klient oʻlsa, event takror kelishi mumkin. Ishlov ID boʻyicha takrorga chidamli boʻlsin. Nomaʼlum, boshqa buyurtmaning yoki tarixdan tozalangan **nol boʻlmagan** cursor **409 Conflict** oladi; klient joriy buyurtma holatini qayta oʻqib, yangi cursor kontraktini belgilashi kerak. Boʻsh sarlavha yoki nol tarixni boshidan boshlaydi; notoʻgʻri matn **400 Bad Request** oladi. Outbox tozalash muddati replay vaʼdasiga mos boʻlsin.

Ataylab notoʻgʻri Content-Type:

```sh
./jonli.sh broken
```
```text
Content-Type SSE emas: text/plain; charset=utf-8
```

`/broken` SSE sarlavhasini yozmaydi. Tuzatish: birinchi tana baytidan **oldin** `w.Header().Set("Content-Type", "text/event-stream")`. `Content-Type` javob turidir; `text/plain` oddiy matn, `charset=utf-8` uning kodlashi.

```sh
./jonli.sh ws
```
```text
echo: holat?
```

WebSocket — ikki yoʻnalishli xabar oqimi uchun. `github.com/coder/websocket v1.8.15`: `Accept`, `Read`, `Write`, context va browser `Origin` tekshiruvi. Xabar 1024 bayt; Read/Write context muddati 5 s. Handler tugaganda `CloseNow`; muvaffaqiyatda normal Close yuboriladi. Kutubxonaning Close handshakeʼi alohida cheklangan yozish/kutish muddatlariga ega, shu sabab butun handler aynan 5 s ichida tugaydi deb vaʼda qilinmaydi. `/ws` — **faqat bitta echo**: kelgan baytni qaytaradi, buyurtma holatini oʻqimaydi yoki oʻzgartirmaydi; autentifikatsiya, pub/sub, yuqori tezlikdagi throughput va production WebSocket servisi vaʼda qilinmaydi. SSE holat uchun yetarli; tez-tez client→server xabar ham kerak boʻlganda ikki yoʻnalishni baholang.

## Idle ulanishlar oʻlchovi

```sh
./jonli.sh cost
```
```text
ulimit -n: 524288
N=1000 goroutines=2007 RSS/conn=30027.8 B fd=1006
N=5000 goroutines=10007 RSS/conn=27637.4 B fd=5006
N=10000 goroutines=20007 RSS/conn=27363.7 B fd=10006
tozalandi: barcha o‘lchov ulanishlari
```

Asl namuna: `_stream/evidence/cost.json`, `.csv`, `cost-run.txt`. Har N uchun yangi **HTTP/1.1** SSE server, alohida klient jarayoni, 2 s idle; baseline va loaded namuna GCdan keyin. `(loaded RSS − baseline RSS) / N`. Idle — ilova eventi yoʻq; boshlangʻich `retry` va keyingi `keepalive` baytlari mumkin. Serverda bazasiz `EmptySource`: **transport narxi**, outbox/query yoki faol xabar yukining benchmarki emas. Bu faqat server RSS oʻsishi; klient va OS yadrosi xarajati kirmaydi. Linux `/proc/PID/status` → taxminiy VmRSS, `/proc/PID/fd` → FD; `runtime.NumGoroutine` → goroutinelar. Bir martalik olingan kuzatuv; capacity, barcha serverlar uchun konstanta yoki tezlik daʼvosi emas. Har serverning baselineʼi 7 goroutine va 6 FD. RSS oʻsishi qariyb **29.3 / 27.0 / 26.7 KiB** har ulanishga; FD **1006 / 5006 / 10006**. Klientlar yopilgach goroutine va FD baselinega qaytdi; RSSning darhol tushmasligi goroutine sizishini isbotlamaydi. Cost oʻz bolalarini toʻxtatadi.

`ulimit -n` deskriptor chegarasi; TCP socket ham deskriptor oladi. Limitni koʻr-koʻrona oshirish capacity rejalash oʻrnini bosmaydi. Proxy/load balancer SSE javobini buferlashi yoki idle timeoutda uzishi mumkin; bufferingni oqim routeʼi uchun moslang, idle timeout va keepalive oraligʻini tekshiring. Flush faqat ilova tarafidagi buferga taʼsir qiladi; proxyning alohida buferini oʻchirmaydi.

```sh
./jonli.sh down
```
```text
tozalandi: gb1006 server va baza
```

Faqat shu laboratoriyaning PIDsi (executable yoʻli tekshiriladi), **gb1006** Docker resurslari tozalanadi. Dalillar qoladi.

## Vazifa va tekshiruv

[TASK.md](TASK.md): faqat `internal/realtime/sse.go`dagi `ParseCursor`ni tugating.

```sh
./jonli.sh up
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 gofmt -l .
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go vet ./...
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Starter `Last-Event-ID "1" uchun 1 kerak, hozir 0` va notoʻgʻri qiymatlar rad etilishi haqidagi oʻzbekcha xabarlar bilan yiqiladi. Solutionda shu testlar oʻtadi:

```sh
(cd solution && GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...)
./jonli.sh down
```

Testlar haqiqiy Postgres bilan har biriga alohida sxema yaratadi. Baza yoʻq boʻlsa aniq Docker buyrugʻi bilan yiqiladi, oʻtkazib yuborilmaydi. Yangi testlar: toʻlov/outbox rollback va idempotency, haqiqiy TCP replay, faol kutuvchiga yangi commit, 64 dan katta batch, begona buyurtma/cursor, MIME xatosi, disconnectda handler tugashi, haqiqiy WebSocket echo va Origin rad etilishi. Eski bozor testlari ham saqlangan. `CGO_ENABLED=0`da `-race` ishga tushmaydi; bu dars race tekshiruvi oʻtkazildi deb daʼvo qilmaydi.

## Manbalar

- [WHATWG HTML §9.2: Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html): format, UTF-8, Last-Event-ID, qayta ulanish, muallif izohlari.
- [net/http](https://pkg.go.dev/net/http): ResponseWriter/Header/Set, Request.Context, ResponseController/Flush/SetWriteDeadline, Flusher, Server, Client/Transport.
- [RFC 6455](https://www.rfc-editor.org/rfc/rfc6455): ikki tomonlama WebSocket protokoli, handshake va xabarlar.
- [coder/websocket](https://pkg.go.dev/github.com/coder/websocket): Accept/Dial/Read/Write/Close/CloseNow/SetReadLimit, MessageText, StatusNormalClosure, Origin.
- [pgx](https://pkg.go.dev/github.com/jackc/pgx/v5) va [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool): transaction/query/scan.
- [Postgres: row locks](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-ROWS), [transactions](https://www.postgresql.org/docs/18/tutorial-transactions.html).
- [runtime](https://pkg.go.dev/runtime), [os](https://pkg.go.dev/os), [bufio](https://pkg.go.dev/bufio), [context](https://pkg.go.dev/context), [strconv](https://pkg.go.dev/strconv), [time](https://pkg.go.dev/time), [strings](https://pkg.go.dev/strings), [fmt](https://pkg.go.dev/fmt), [io](https://pkg.go.dev/io), [sync](https://pkg.go.dev/sync), [net](https://pkg.go.dev/net), [flag](https://pkg.go.dev/flag), [encoding/json](https://pkg.go.dev/encoding/json), [os/signal](https://pkg.go.dev/os/signal), [syscall](https://pkg.go.dev/syscall), [testing](https://pkg.go.dev/testing), [httptest](https://pkg.go.dev/net/http/httptest), [errors](https://pkg.go.dev/errors), [log](https://pkg.go.dev/log): yangi labning barcha API guruhlari.
- [Linux proc_pid_status](https://man7.org/linux/man-pages/man5/proc_pid_status.5.html), [proc_pid_fd](https://man7.org/linux/man-pages/man5/proc_pid_fd.5.html), [NGINX buffering](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_buffering).
