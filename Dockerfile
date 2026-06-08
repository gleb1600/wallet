# ---- build stage ----
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /wallet ./cmd/server

# ---- runtime stage ----
FROM alpine:3.20

RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /wallet /app/wallet
COPY --from=builder /app/db/migrations /app/db/migrations

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/wallet"]
