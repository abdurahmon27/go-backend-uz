# GB-10.05 · gRPC va protobuf: ichki qoldiq kontrakti

Kurs: **Go backend: noldan guru'gacha**, bozor, dars **78**.
**Tanlov darsi:** ichki servislar uchun tipli kontrakt kerak boʻlsa oling; public REST/JSON bilan davom etuvchilar tashlab oʻtishi mumkin.

Video: kanaldagi [Go backend playlisti](https://www.youtube.com/@abdurahmon27/playlists), “Golang backend #78”.
Yozma dars: [haywan.uz/lab](https://haywan.uz/lab).
Oldingi: [GB-10.04 · nosozlikni dalil bilan tekshirish](../gb-10-04-nosozlik).
Asos: [GB-4.08 · katalog HTTP API](../gb-4-08-katalog-api) (papka nomi katalogda).
Keyingi: GB-10.06 · SSE/WebSocket (kanaldagi playlistda).
N−3 eslash: GB-10.02 · trace kontekstni jarayonlar orasida aniq uzatish.

> **Go versiyasi.** Modul 2 dan boshlab darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`).
> Sizda eskiroq Go boʻlsa, `go run`/`go test` kerakli toolchainni yuklab olishi mumkin.
> Bu papkadagi barcha natijalar `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` bilan olingan.
> `GOTOOLCHAIN=local` qoʻyilgan boʻlsa, kerakli Goʼni [go.dev/dl](https://go.dev/dl/)dan oʻrnating.

Bu **GB-10.04 solutionining toʻliq snapshoti**. Product/Order/User, API, transaction, jobs/outbox,
metrics va tracing saqlangan. Yangi `proto/`, `internal/stockpb`, `internal/stockrpc`,
`cmd/stock`, `cmd/stocksorov`, `cmd/rpclab`, `rpc.sh` va `_rpc/` qoʻshildi.
`GetStock` faqat qoldiqni oʻqiydi. U rezervatsiya emas: buyurtmadagi haqiqiy kamaytirish va tekshirish
avvalgi Postgres transactionida qoladi. API buyurtma yoʻli yangi servisga avtomatik koʻchirilmagan.
`cmd/stocksorov` buyurtmadan oldingi ichki preview chaqiruvini koʻrsatadi.

`diff -ru ../gb-10-04-nosozlik/solution .` farqni koʻrsatadi (solution va dalil papkalari ham roʻyxatga tushadi).
Inherited `_video/`, `_load/`, `_gameday/`, `natija/`, POSTMORTEM/REJA fayllari tarixiy dalildir;
ularning eski oʻlchovlari ushbu darsning gRPC raqamlari emas. Asosiy yangi dalil `_rpc/evidence/`da.

## Ishga tushirish

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
./rpc.sh call
```

```
InvalidArgument
product_id=150 stock=7
```

`rpc.sh` shu ikki muhit oʻzgaruvchisini oʻzi ham eksport qiladi. `call` avval notoʻgʻri nol IDni tekshiradi, soʻng toʻgʻri qoldiqni soʻraydi. Go orqali `cmd/rpclab` ishlaydi.
U haqiqiy loopback TCP listener va `grpc.NewClient` yaratadi; server ham, mijoz ham bitta jarayonda,
lekin chaqiruv tarmoq stekidan oʻtadi. Port `127.0.0.1:0`: OS boʻsh port tanlaydi. Fixture:
Product ID 150, Name olma, Price 1200000 tiyin, Stock 7. Server `Get`dan kelgan Productni javobga oʻgiradi.
`defer Close` ikkala listenerni, klient ulanishini va idle HTTP transportini yopib, server goroutinlarini kutadi.
`insecure.NewCredentials` **faqat lokal lab**: TLS/auth yoʻq. Production ichki servisida ham TLS/mTLS va auth siyosati kerak.

Boshqa jarayondagi server/client ham ishlaydi. Ikkita terminal:

```sh
go run ./cmd/stock -demo -addr 127.0.0.1:19055
go run ./cmd/stocksorov -addr 127.0.0.1:19055 -id 150
```

Natija: `stock 127.0.0.1:19055`, soʻng `product_id=150 stock=7`. Serverni Ctrl-C bilan toʻxtating.
`-demo` boʻlmasa mavjud `Store.Get` ishlaydi: avval Compose db va migratsiyalarni tayyorlang,
`DATABASE_URL=postgres://bozor:bozor-lab@localhost:15953/bozor` qoʻying va bazadagi IDni soʻrang.
Mavjud Store bilan haqiqiy DB adapter testining natijasi `_rpc/evidence/db-run.txt`da.
Bu test vaqtinchalik sxemaga migratsiya va seedni qoʻllaydi, keyin sxemani oʻchiradi.

## Kontrakt va generator

`proto/bozor/inventory/v1/stock.proto`: `package bozor.inventory.v1` — protobuf nomlar sohasi;
`go_package` — Go import yoʻli. `message` soʻrov/javob shakli, maydon raqami wireʼdagi identifikator.
`rpc GetStock` bitta soʻrov va bitta javob: unary RPC. Nollar business tekshiruvini almashtirmaydi:
server product_id musbatligini tekshiradi. `int64`ning proto3 defaulti nol.

Generatorlar kerak boʻlsa:

```sh
./tools/install.sh
./rpc.sh generate
```

```
stock.pb.go
stock_grpc.pb.go
```

Bu fayllar repoda bor; oddiy build/testga buf/protoc kerak emas. **Systemga hech narsa oʻrnatilmaydi**:
`GOBIN` shu papkaning `tools/bin`i. Buf CLI **v1.50.0**, protoc-gen-go **v1.36.12**,
protoc-gen-go-grpc **v1.5.1**, benchstat **v0.0.0-20261117185222-4febdb082b2c**.
`protoc` alohida kerak emas: Buf protoʼni kompilyatsiya qilib, mahalliy pluginlarni chaqiradi.
`buf.gen.yaml`dagi local/out/opt — qaysi plugin, natija joyi va modul prefiksini kesish qoidasi.
Runtime: grpc **v1.85.0**, protobuf **v1.36.12**; aniq bogʻliqliklar go.mod/go.sumda.

`server.go` `UnimplementedInventoryServer`ni qiymat sifatida embed qiladi; `GetStock` generated interfeysga mos.
`RegisterInventoryServer` uni serverga bogʻlaydi, `NewInventoryClient` mijozni yaratadi.
`grpc.NewClient` I/Oni darhol boshlamaydi: haqiqiy ulanish birinchi RPCda boshlanadi.

## Deadline va xatolar

Avval natijani taxmin qiling: server 200ms ishlaydi, ulanish oldindan qizdirilgan, klient limiti 20ms.

```sh
./rpc.sh deadline
./rpc.sh codes
```

```
DEADLINE_EXCEEDED
server 200ms; client 20ms
id=0 InvalidArgument
id=999 NotFound
offline Unavailable
```

`WithTimeout` → chaqiruv `ctx`si → generated klient → server `ctx`si → reader `Get`.
Reader timer yoki `ctx.Done()`ni kutadi. Muddat server fon ishini majburan oʻldirmaydi;
kod cancellationni tekshirishi kerak. Qizdirish 1s bilan, oʻlchovdan oldin; limitli chaqiruv faol serverga boradi.
`offline` — fixture qaytargan aniq vaqtinchalik manba xatosi. Bu fizik tarmoq uzilishi degan daʼvo emas.
Nomaʼlum SQL/ichki xatolar `Internal` va xavfsiz matn boʻladi;
oʻralgan context xatolari ham doim biz belgilagan xavfsiz matnni oladi. `cmd/stock` ichki sababni
serverdagi `slog`ga yozadi; lokal fixture demosi jim.  `Unavailable`ni har xatoga qoʻymang.

| ichki gRPC | HTTP chegaramizdagi maʼno | holat |
|---|---|---|
| InvalidArgument | 400 | ID notoʻgʻri |
| NotFound | 404 | mahsulot yoʻq |
| Unavailable | 503 | manba vaqtincha yoʻq |
| DeadlineExceeded | 504 | kutish muddati tugadi |
| Internal / nomaʼlum | 500 | ichki xato |

Bu dastur siyosati; gRPC HTTP statusini avtomatik tarjima qilmaydi.
Mavjud bozor `cmd/api/problem.go`dagi 400/404, `preview.go`dagi 503 va game dayʼdagi 504 maʼnolari qayta ishlatiladi.
400 bu yerda notoʻgʻri ID uchun; eski API biznes validationning ayrim turlari uchun 422 ishlatadi.
`http_status.go`da oxirgi ikki holat ochiq: starter 500 beradi. `OrderPreview` ham vazifa: starter 501 beradi;
learner haqiqiy GetStock chaqiruvini 50ms deadline bilan yozib, natijani shu xaritadan oʻtkazadi.

## Baytlar: aynan bitta javob

```sh
./rpc.sh wire
```

```
hex: 08 96 01 10 07
protobuf: 5 B
JSON: {"product_id":150,"stock":7}
JSON: 28 B
```

Bu `proto.Marshal` bilan **message payload**, paket capture emas. `08`: field 1, wire type 0 (varint).
Tag = field number ×8 + wire type. `96 01` — 150 varinti: har baytdan 7 qiymat biti,
yuqori bit davom borligini bildiradi; pastki guruhlar 22 va 1, 22 + 1×128 =150.
`10` hex — field 2, wire type 0; `07` — stock 7. Nomlar yuborilmaydi; decoderga .proto kerak.
JSON shu ikki `int64`ning `encoding/json` shakli, **ProtoJSON emas**. Nomlar va tinish belgilar hisobga kirgan.
TLS/HTTP2/gRPC frame va trailerlar, request/headerlar bu besh baytga kirmaydi. Boshqa qiymatlarda hajm oʻzgaradi.

## Compatibility: rename va renumber

```sh
./rpc.sh rename
./rpc.sh renumber
```

`rename`: stock → available, tag 2 oʻzgarmaydi. `WIRE: OK`; lekin FILE siyosati xato beradi:

```
proto/bozor/inventory/v1/stock.proto:11:9:Field "2" on message "GetStockResponse" changed name from "stock" to "available".
```

`renumber`: stock =2 oʻrniga =3; hatto WIRE ham xato beradi:

```
_rpc/renumber/proto/bozor/inventory/v1/stock.proto:9:1:Previously present field "2" with name "stock" on message "GetStockResponse" was deleted without reserving the number "2".
```

Wrapper haqiqiy `buf breaking` exit kodini tekshiradi va saqlangan asl xabarni chiqaradi.
Asosiy `buf.yaml` **FILE** (generated API va JSON nomlarini ham himoya qiladi).
Taqqoslash fixturelari `_rpc/{base,rename,renumber}`: faqat bitta maydon farqi, WIRE kontraktini ajratib koʻrsatadi.
Renumber eski oʻquvchi uchun stockni nomaʼlum field qiladi; oʻqilgan eski stock default nolga tushishi mumkin.
ProtoJSON protobufning belgilangan JSON xaritasi; rename undagi nomni oʻzgartiradi.
Bu labning alohida StockJSON structidagi `json:"stock"` tagi avtomatik oʻzgarmaydi.
Yangi maydon qoʻshing; oʻchirilgan raqam va nomni reserved qiling, eski maʼnoni boshqa raqamga koʻchirmang.

## Halol lokal oʻlchov

```sh
./rpc.sh bench
./rpc.sh latency
./rpc.sh allocs
```

```
n=10; localhost; TLS yo‘q
gRPC: 40.27 us/op
JSON HTTP: 26.31 us/op
gRPC: 167 allocs/op
JSON HTTP: 88 allocs/op
```

`bench.py`: bir xil `BenchmarkUnary`, 50 warmup, keyin `b.Loop`, 300ms, protokollar tartibi almashgan
10 juft run. `taskset -c 2`, `GOMAXPROCS=1`, i5-12450H; server **va** klient shu jarayonda/yadroda.
CPU affinity eksklyuziv yadro bermaydi: fondagi ishlar bor, loadavg muhit.txtda saqlangan.
Har chaqiruvda 1s context limiti, bir xil ProductReader, ID va javob qiymatlari; payload validation ham ikkala tomonda.
Ulanishlar qayta ishlatiladi, yangi handshake oʻlchovga kirmaydi. gRPC HTTP/2; stdlib JSON handler HTTP/1.1 keep-alive.
Server va klientning jarayondagi Go allocationlari birga hisoblanadi; kernel/tashqi jarayon xotirasi emas.
Postgres, TLS/auth, tracing, kompressiya, parallel yuk va katta payload yoʻq.
Bu median amortizatsiyalangan **ns/op** benchmark; tarmoq p99 yoki production throughput emas.
JSONning kamroq maydoni uni doim tez qiladi degan xulosa ham yoʻq.

`benchstat.txt`: 95% oraliqlar, p qiymati, B/op va allocs/op toʻliq qolgan.
Bu runʼda 40.27µ ±84% va 26.31µ ±72%; 10.800KiB/op va 7.283KiB/op; 167 va 88 allocations.
Final runʼda tarqalish juda keng (95% oraliq ±84%/±72%); mashina umumiy.
Bu medianlardan umumiy tezlik reytingi chiqarmang. Har qaytarishda yangi qiymatlar chiqishi mumkin; videodagi raqamlar shu saqlangan runʼga tegishli.
**Kichik payload butun RPCning tezligini kafolatlamadi**: bu mashinada JSON HTTP kamroq vaqt va allocation oldi.
Public API, browser va qoʻlda debugging uchun REST/JSON koʻpincha yetarli.
Ichki typed contract, ko‘p klient kodi, streaming talabi boʻlsa gRPC xarajati oqlanishi mumkin.
Streaming — bir chaqiruvda xabarlar oqimi; bugungi kod faqat unary.

## Vazifa va toʻliq tekshiruv

[TASK.md](TASK.md): OrderPreview orqali deadline saqlangan haqiqiy unary klient yozing;
HTTP chegarasida Unavailable/DeadlineExceededni toʻgʻri qaytaring.
`solution/` oʻz go.mod/go.sumi va xuddi shu testlarga ega, mustaqil ishlaydi.

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
gofmt -l .
go vet ./...
go test ./...
(cd solution && go test ./...)
```

Starterda TestHTTPTask va TestHTTPTaskOrderPreview o‘zbekcha vazifa xabarlari bilan FAIL; solutionʼda barcha paketlar `ok`.
Toʻliq real output: `_rpc/evidence/{starter,solution,vet,overlay}.txt`.
Yechimni boshqa papkaga qoʻllash: starter nusxasidagi `cmd/` va `internal/`ni solutiondagi shu papkalar bilan almashtiring,
soʻng o‘sha nusxada `go test ./...`. Asl papkaga tegmasdan tekshirilgan.

Compose project **gb1005**, faqat db ishga tushirildi: loopback **15953**.
Boshqa inherited xizmat portlari ham shu papkada alohida: 15954/15955, 18953, 18574, 19253, 16853, 14553.
Lokal RPC ephemeral portlar; alohida server 19055. Tozalash: `docker compose down -v --remove-orphans`
(faqat gb1005). Boshqa konteynerlar va volumelarga tegmang. `_rpc/evidence` dalillari qoladi.

## Manbalar va API

- [gRPC Go basics](https://grpc.io/docs/languages/go/basics/): service, unary server/client, generated code.
- [gRPC deadlines](https://grpc.io/docs/guides/deadlines/), [status codes](https://grpc.io/docs/guides/status-codes/).
- [Proto3 guide](https://protobuf.dev/programming-guides/proto3/), [field numbers](https://protobuf.dev/programming-guides/proto3/#assigning).
- [Protobuf encoding](https://protobuf.dev/programming-guides/encoding/): tag, varint, field name wireʼga kirmaydi.
- [Go generated code](https://protobuf.dev/reference/go/go-generated/): go_package va generated getterlar.
- [Buf generate](https://buf.build/docs/generate/), [breaking](https://buf.build/docs/breaking/), [rules](https://buf.build/docs/breaking/rules/).
- [grpc v1.85.0 API](https://pkg.go.dev/google.golang.org/grpc@v1.85.0): NewServer, Serve, Stop, GracefulStop, NewClient, WithTransportCredentials, ClientConn.Close.
- [codes](https://pkg.go.dev/google.golang.org/grpc/codes), [status](https://pkg.go.dev/google.golang.org/grpc/status): Error, Code, Convert, Err.
- [insecure](https://pkg.go.dev/google.golang.org/grpc/credentials/insecure): NewCredentials.
- [proto](https://pkg.go.dev/google.golang.org/protobuf/proto): Marshal, Unmarshal.
- [context](https://pkg.go.dev/context), [net](https://pkg.go.dev/net), [net/http](https://pkg.go.dev/net/http), [httptest](https://pkg.go.dev/net/http/httptest).
- [encoding/json](https://pkg.go.dev/encoding/json), [strconv](https://pkg.go.dev/strconv), [errors](https://pkg.go.dev/errors), [fmt](https://pkg.go.dev/fmt), [io](https://pkg.go.dev/io), [time](https://pkg.go.dev/time).
- [testing](https://pkg.go.dev/testing): B.Loop, ReportAllocs, test cleanup; [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).
- [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool), [net](https://pkg.go.dev/net): New/Ping/Close, OpError; context sababi avval saqlanadi.
- [slog](https://pkg.go.dev/log/slog) (`Logger.ErrorContext`, `Default`), [signal](https://pkg.go.dev/os/signal), [os](https://pkg.go.dev/os), [syscall](https://pkg.go.dev/syscall), [flag](https://pkg.go.dev/flag), [log](https://pkg.go.dev/log).

Hech dastur yozmagan boʻlsangiz, avval [Mohirdev Go](https://mohirdev.uz/) kabi noldan dasturlash kursini koʻring.
