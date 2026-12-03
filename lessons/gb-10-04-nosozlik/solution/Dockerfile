# 1-bosqich: yigʻish. Go kompilyatori faqat shu bosqichda.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# GB-9.01: bitta image, bir necha binary: /api (standart), /worker va GB-9.04: /relay (compose'da entrypoint bilan).
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker ./cmd/relay

# 2-bosqich: ishga tushirish. Faqat binary; root emas.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/api /api
COPY --from=build /out/worker /worker
COPY --from=build /out/relay /relay
USER nonroot:nonroot
ENTRYPOINT ["/api"]
