# GB-9.07: tayyor javob

> **Go versiyasi.** Go 1.27 (`go.mod`); tekshiruv `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0`.

Avval ota papkada `docker compose up -d --wait db redis`.
Shu papkada `go test ./...` hammasi oʻtadi. Toʻliq tavsif va manbalar: [README](../README.md).
`ChangePrice` yozuv muvaffaqiyatidan keyin `Invalidate` chaqiradi; kechikkan SET poygasi TTL bilan cheklangan.
