FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /app ./cmd/app

FROM alpine:3.20
COPY --from=builder /app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
