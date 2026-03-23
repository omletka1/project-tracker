FROM golang:1.22-alpine AS builder
WORKDIR /app

# Копируем зависимости из папки backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Копируем все файлы проекта
COPY . .

# Собираем бинарник (путь до main.go теперь backend/main.go)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./backend/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Копируем бинарник из билдера
COPY --from=builder /app/main .

# Копируем фронтенд (он лежит в корне проекта)
COPY ./frontend/ ./frontend/

EXPOSE 8080
CMD ["./main"]