FROM golang:alpine AS builder

WORKDIR /app
COPY . .
RUN go mod init github.com/campus-connect/go-service \
    && go get github.com/gin-gonic/gin \
    && go get github.com/lib/pq \
    && go get github.com/joho/godotenv \
    && go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# --- Minimal calisma imaji ---
FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/.env.example .env

EXPOSE 8080

CMD ["./main"]
