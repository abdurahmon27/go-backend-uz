# Vazifa: qayta ulanish cursorini tekshirish

SSE handler `Last-Event-ID`dan qaysi eventdan keyin davom etishni aniqlaydi. `internal/realtime/sse.go`dagi **ParseCursor** hozir har doim nol qaytaradi. Bu takrorni keltirib chiqaradi va notoʻgʻri soʻrovni qabul qiladi.

Faqat shu funksiyani toʻldiring:

1. Boʻsh matn → `0, nil` (birinchi ulanish).
2. Faqat `0`–`9` raqamlaridan iborat matn → `int64` qiymati, `nil`. Nol va boshdagi nollar mumkin.
3. Minus/plus, boʻsh joy, harf, yangi qator yoki `int64`dan oshish → `0, ErrCursor`.

`strconv.ParseInt(text, 10, 64)` oldin raqamlar tekshirilgandan keyin ishlatilishi mumkin. `10` — oʻnlik sanoq, `64` — bit chegarasi; overflow xato qaytaradi. `strconv`ni import qiling. Testlarni va serverning qolgan qismini oʻzgartirmang.

Tekshiruv (shu papkada):

```sh
./jonli.sh up
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Tugagach `./jonli.sh down`. Faqat cursor testini tez tekshirish: `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./internal/realtime -run TestCursorTask`.

Ishoralari:

- Boʻsh matnni oldin ajrating; `for _, ch := range text` har belgini tekshiradi.
- `ch < '0' || ch > '9'` boʻlsa `ErrCursor` qaytaring; `ParseInt`ning oʻzi plus belgisini ham qabul qilishi mumkin.
- ParseInt xatosini ham `ErrCursor`ga aylantiring. Toʻgʻri IDni nolga almashtirmang.

Misollar: `"" → 0`; `"42" → 42`; `"-1"`, `"+1"`, `" 1"`, `"9223372036854775808" → ErrCursor`.

Toʻliq oqimni `./jonli.sh pay`, `./jonli.sh cut`, `./jonli.sh ship`, `./jonli.sh resume` bilan qayta koʻrish mumkin. Namoyish skripti reference solutionni quradi; sizning javobingizni **go test** tekshiradi.
