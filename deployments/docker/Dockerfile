# 多阶段构建 Dockerfile for jhi
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w" \
    -o jhi \
    src/cmd/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata curl

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /build/jhi .
COPY --from=builder /build/src/config/config.yaml ./config/

RUN mkdir -p /app/logs && \
    chown -R appuser:appuser /app

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

ENV APP_ENV=production
ENV TZ=Asia/Shanghai
ENV CONFIG_PATH=/app/config/config.yaml

CMD ["./jhi"]