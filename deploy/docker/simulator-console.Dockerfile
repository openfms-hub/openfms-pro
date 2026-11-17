FROM golang:1.26-alpine AS builder
WORKDIR /app
ARG BUILD_VERSION=v1.89
ARG BUILD_COMMIT=unknown
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN BUILD_TIME="$(date -u '+%Y-%m-%dT%H:%M:%SZ')" && \
    CGO_ENABLED=0 go build \
    -ldflags "-X main.buildVersion=${BUILD_VERSION} -X main.buildCommit=${BUILD_COMMIT} -X main.buildTime=${BUILD_TIME}" \
    -o /simulator-console ./cmd/simulator-console

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=builder /simulator-console /simulator-console
EXPOSE 8090
ENTRYPOINT ["/simulator-console"]
