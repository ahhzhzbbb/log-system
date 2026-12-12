#builder
FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o sys-bin ./cmd/log-sys/main.go

#runtime
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/sys-bin .

EXPOSE 8080

CMD ["./sys-bin", "-cpuprofile=log-sys.prof"]