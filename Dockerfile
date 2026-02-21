FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum и устанавливаем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем все файлы проекта (включая docs.go!)
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/app

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Копируем бинарник и папку docs
COPY --from=builder /app/main .
COPY --from=builder /app/docs ./docs

EXPOSE 8080
CMD ["./main"]