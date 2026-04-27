FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o stress-test ./cmd/stress-test

FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/stress-test /app/stress-test

ENTRYPOINT ["/app/stress-test"]
