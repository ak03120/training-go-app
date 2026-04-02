FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o goapp

FROM alpine:latest AS executor
WORKDIR /app
COPY --from=builder /app/goapp /app/goapp
EXPOSE 8080
ENTRYPOINT ["./goapp"]