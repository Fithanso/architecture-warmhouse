FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /temperature-api .

FROM alpine:3.21
COPY --from=builder /temperature-api /usr/local/bin/temperature-api
EXPOSE 8081
CMD ["temperature-api"]
