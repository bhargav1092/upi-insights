FROM golang:1.21-alpine AS builder

WORKDIR /build
COPY . .

RUN go build -v -o upi-insights .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /build/upi-insights .

EXPOSE 8080
CMD ["./upi-insights", "--server"]
