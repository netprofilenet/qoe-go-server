# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o qoe-server ./cmd/qoe-server

# Runtime stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates && \
    addgroup -S qoe && adduser -S qoe -G qoe

WORKDIR /app

COPY --from=builder /app/qoe-server .
COPY --from=builder /app/web ./web
COPY --from=builder /app/config ./config

ENV HTTP_PORT=3000
ENV SERVER_ID=docker
ENV SERVER_LOCATION="Docker Server"

EXPOSE 3000

USER qoe

CMD ["./qoe-server"]
