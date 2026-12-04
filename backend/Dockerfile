# Stage 1: Build the Go binary
FROM golang:alpine AS builder

WORKDIR /app

# Instalar certificados SSL necessários para chamadas HTTPS à API do Mercado Pago
RUN apk add --no-cache ca-certificates git

# Cache de dependências
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fonte
COPY . .

# Compilar binário estático
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server main.go

# Stage 2: Runtime image mínima
FROM alpine:3.20

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

ENV TZ=America/Sao_Paulo

COPY --from=builder /app/server .
COPY --from=builder /app/.env* ./

EXPOSE 8080

CMD ["./server"]
