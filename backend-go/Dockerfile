# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app

# 모듈 캐시 활용을 위해 go.mod / go.sum 먼저 복사
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /app/server .

FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata wget \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app

COPY --from=builder /app/server /app/server

USER app

ENV SERVER_PORT=8080 \
    GIN_MODE=release \
    TZ=Asia/Seoul

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${SERVER_PORT}/health" || exit 1

CMD ["./server"]
