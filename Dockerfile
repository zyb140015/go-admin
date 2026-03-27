FROM golang:1.25 AS builder

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/go-admin ./main.go \
    && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/init-admin ./cmd/init_admin

FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/go-admin /app/go-admin
COPY --from=builder /out/init-admin /app/init-admin

RUN mkdir -p /app/uploads

EXPOSE 8081

CMD ["/app/go-admin"]
