# ---- Build Stage ----
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Cache dependency downloads
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# ---- Runtime Stage ----
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy only the compiled binary
COPY --from=builder /app/server .

# Copy swagger docs (needed at runtime)
COPY --from=builder /app/docs ./docs

EXPOSE 8080

CMD ["./server"]
