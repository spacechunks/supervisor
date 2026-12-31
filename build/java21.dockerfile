FROM golang:1.27.5-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git
COPY ../go.mod go.sum ./
COPY ../vendor .
RUN go mod download
COPY ../.. .
RUN mkdir bin
RUN go build -mod vendor -o bin ./cmd/supervisor

FROM sapmachine:21-ubuntu-24.04
WORKDIR /bin
RUN apt-get update && apt-get install -y ca-certificates
COPY --from=builder /build/bin/supervisor supervisor
ENTRYPOINT ["/bin/supervisor"]
