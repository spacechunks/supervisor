FROM golang:1.27.5-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git
COPY ../go.mod go.sum ./
COPY ../vendor .
RUN go mod download
COPY ../.. .
RUN mkdir bin
RUN go build -mod vendor -o bin ./cmd/supervisor

FROM alpine:3.25
RUN apk add --no-cache ca-certificates curl
WORKDIR /bin
COPY --from=builder /build/bin/supervisor supervisor
ENTRYPOINT ["/bin/supervisor"]