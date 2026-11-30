# 1-bosqich: yigʻish. Go kompilyatori faqat shu bosqichda.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# GB-9.01: bitta image, ikki binary: /api (standart) va /worker (compose'dagi worker servisi: entrypoint ["/worker"]).
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker

# 2-bosqich: ishga tushirish. Faqat binary; root emas.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/api /api
COPY --from=build /out/worker /worker
USER nonroot:nonroot
ENTRYPOINT ["/api"]
