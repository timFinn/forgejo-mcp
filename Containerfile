FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY *.go ./
COPY go.mod ./
RUN go mod tidy && go mod download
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
