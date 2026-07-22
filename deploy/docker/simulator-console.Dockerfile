FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /simulator-console ./cmd/simulator-console

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=builder /simulator-console /simulator-console
EXPOSE 8090
ENTRYPOINT ["/simulator-console"]
