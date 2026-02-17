FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /webcharge .

FROM alpine:3.23

WORKDIR /app

COPY --from=builder /webcharge /usr/local/bin/webcharge

ENTRYPOINT ["/usr/local/bin/webcharge"]