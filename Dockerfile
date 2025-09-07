FROM golang:1.25.0 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o wbtest main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/wbtest .
COPY --from=builder /app/internal/templates ./internal/templates/

EXPOSE 8080

CMD ["./wbtest"]