# Dockerfile — Bahasa Pemrograman Garudaku & Framework Nusantara
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY bootstrap/compiler-go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/garudaku ./cmd/garudaku

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/garudaku /usr/local/bin/garudaku
COPY . .
EXPOSE 8080
CMD ["garudaku", "run", "sumber/utama.gku"]
