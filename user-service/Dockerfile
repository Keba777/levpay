# user-service/Dockerfile
FROM golang:1.20-alpine AS builder
RUN apk add --no-cache ca-certificates git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /usr/local/bin/user-service ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /usr/local/bin/user-service /usr/local/bin/user-service
WORKDIR /app
EXPOSE 8081
ENV PORT=8081
CMD ["/usr/local/bin/user-service"]
