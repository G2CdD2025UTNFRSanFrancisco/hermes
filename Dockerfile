FROM golang:1.24-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server ./cmd/server

FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/
COPY --from=builder /app/server .

ENV UDP_PORT=8765 \
    HTTP_PORT=5555

EXPOSE 8765/udp
EXPOSE 5555/tcp

CMD ["./server", "--env", "production"]
