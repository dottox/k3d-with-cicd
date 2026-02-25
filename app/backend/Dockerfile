FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o backend main.go

FROM alpine:3.23.3
WORKDIR /app

RUN adduser -D -u 10001 appuser
COPY --from=builder /app/backend .
EXPOSE 8080
USER appuser
CMD ["./backend"]

# Comment 