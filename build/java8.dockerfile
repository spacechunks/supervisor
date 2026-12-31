FROM golang:1.27.5-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git
COPY ../go.mod go.sum ./
COPY ../vendor .
RUN go mod download
COPY ../.. .
RUN mkdir bin
RUN go build -mod vendor -o bin ./cmd/supervisor

FROM eclipse-temurin:8u514-b01-jdk-jammy
WORKDIR /bin
RUN apt-get update && apt-get install -y ca-certificates
COPY --from=builder /build/bin/supervisor supervisor
ENTRYPOINT ["/bin/supervisor"]