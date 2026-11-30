# 1-bosqich: yigʻish. Go kompilyatori faqat shu bosqichda.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# GB-8.06: versiya (commit) binary'ga yoziladi: -X main.version=… kod ichidagi "dev"ni almashtiradi.
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /api ./cmd/api

# 2-bosqich: ishga tushirish. Faqat binary; root emas.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /api /api
USER nonroot:nonroot
ENTRYPOINT ["/api"]
