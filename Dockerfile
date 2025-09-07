# --- Build stage ---
FROM golang:1.24-alpine AS builder
WORKDIR /app

# Copia dependências e baixa módulos
COPY go.mod go.sum ./
RUN go mod download

# Copia o restante do código
COPY . .

# Compila o binário do servidor
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

# --- Final stage ---
FROM alpine:latest
WORKDIR /app

# Copia o binário compilado
COPY --from=builder /app/server .

# Expõe porta 8080
EXPOSE 8080

# Comando para rodar a aplicação
CMD ["./server"]
