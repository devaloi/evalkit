# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o bin/evalkit ./cmd/evalkit/

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/bin/evalkit /usr/local/bin/evalkit

VOLUME ["/suites"]

ENTRYPOINT ["evalkit"]
CMD ["--help"]
