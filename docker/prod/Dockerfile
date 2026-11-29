# ---- Build stage ----
FROM golang:1.27.3-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/app

# ---- Runtime stage ----
FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app
COPY --from=builder /out/app /app/app

# Jalankan sebagai user non-root
USER app

# Hanya dokumentasi: port sebenarnya ditentukan env PORT (diisi compose.prod.yaml dari .env).
EXPOSE 4010

ENTRYPOINT ["/app/app"]
