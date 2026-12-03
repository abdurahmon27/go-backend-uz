# Vazifa: batch kunlik kvota

Bu bozor uchun **bizning variantimiz**, LeetCode matni emas. Videodagi bir marta yigʻish gʻoyasini oraliq yangilashga qoʻllang.

Videodagi `ApplyQuota` yakuniy kunlik qiymatlarni qaytaradi va papkada tayyor. Siz yangi natija talabini yozasiz: `quota.go` dagi `FirstOverQuota(n int, updates []Update, limit int64) int`.

n kun dastlab nol. Har `Update{Left,Right,Delta}` ikkala chegara ham kiradigan oraliqqa Delta qoʻshadi. **Barcha** yangilashlar qoʻllangach, yakuniy kvotasi limitʼdan qatʼiy katta boʻlgan eng birinchi kunning noldan boshlangan indeksini qaytaring. Hech qaysi kun oshmasa yoki n=0 boʻlsa `-1`. Tenglik oshish emas. Yangilashlar manfiy ham boʻladi: orada oshgan qiymat keyin kamayishi mumkin; faqat yakuniy holat tekshiriladi.

Misol: n=5, `{Left:1,Right:3,Delta:7}` va `{Left:2,Right:4,Delta:-2}`, limit=6 → javob `1`. Yakuniy `[0,7,5,5,-2]` da birinchi oshgan kun birinchi indeksda. limit=7 boʻlsa `-1`.

Kirish updates sliceʼini, uning qiymatlari va tartibini oʻzgartirmang. n≥0; barcha indekslar yaroqli; limit≥0; barcha oraliq va yakuniy yigʻindilar int64ʼga sigʻadi. n=0 boʻlsa updates boʻsh. Tayyor `ApplyQuota`dan foydalanish mumkin; prefix scan ichida bevosita limitni tekshiradigan yechim ham qabul qilinadi. Har oraliqning ichini qayta aylanmasdan ishlashni saqlang. Checker vaqtni oʻlchamaydi; funksional testdan oʻtish murakkablikni sertifikatlamaydi.

Hozir starter har doim `-1` qaytaradi, shuning uchun oshgan kun bor misolda Uzbek xabar bilan yiqiladi.

Tekshiruv (papka ichida):

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Tugadi = barcha testlar `ok`. Testlar tenglik, oxirgi kun, ustma-ust va manfiy yangilashlar, katta int64 hamda 2000 qatʼiy seedʼli kirishni mustaqil oracle bilan solishtiradi. `solution/` tayyor javob, mustaqil modul.

Ishoralar:

1. Boshlanish va taʼsir tugaydigan **keyingi** kunni yozing; n+1 element oxirgi bekor qilishga joy beradi.
2. Faqat yakuniy kvotani limit bilan solishtiring. Birinchi mos kunni qaytaring; hech biri mos kelmasa -1.
3. sum ham int64 boʻlsin. limit bilan teng qiymat oshmagan; yangi natija indeks, kvotalar sliceʼi emas.

Video masalalari uchun havolalar:

Asl masala: https://leetcode.com/problems/range-sum-query-immutable/

Asl masala: https://leetcode.com/problems/subarray-sum-equals-k/

Asl masala: https://leetcode.com/problems/product-of-array-except-self/
