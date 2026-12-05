# --- Builder Stage ---
FROM golang:1.27.3-alpine AS builder
WORKDIR /app
ENV GOFLAGS=-mod=vendor
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -ldflags="-s -w" -o /app/main .

# --- Development Stage ---
FROM golang:1.27.3-alpine AS dev
WORKDIR /app
RUN apk --no-cache add git bash curl
ENV GOFLAGS=-mod=vendor
COPY . .
RUN adduser -D -u 1001 appuser && chown -R appuser:appuser /app
USER appuser
EXPOSE 8020

CMD ["tail", "-f", "/dev/null"]

# --- Runtime / Production Stage ---
FROM alpine:3.21 AS prod
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/main .
RUN adduser -D -u 1001 appuser && chown -R appuser:appuser /app
USER appuser

EXPOSE 8080

CMD ["./main"]