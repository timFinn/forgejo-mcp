FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY go.sum* ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o forgejo-mcp .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/forgejo-mcp .

# Default to HTTP transport for service deployment
ENV TRANSPORT=http
ENV PORT=3000

EXPOSE 3000

ENTRYPOINT ["/app/forgejo-mcp"]
