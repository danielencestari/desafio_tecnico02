# Multi-stage build para otimizar o tamanho da imagem final

# Estágio 1: Build
FROM golang:1.21-alpine AS builder

# Instalar dependências de build
RUN apk add --no-cache git ca-certificates tzdata

# Definir diretório de trabalho
WORKDIR /app

# Copiar go.mod e go.sum primeiro (para cache de dependências)
COPY go.mod go.sum ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o load-tester \
    cmd/main.go

# Estágio 2: Runtime
FROM alpine:latest

# Instalar certificados CA para HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Criar usuário não-root para segurança
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Definir diretório de trabalho
WORKDIR /app

# Copiar binário do estágio de build
COPY --from=builder /app/load-tester .

# Criar diretório para relatórios
RUN mkdir -p /app/reports && \
    chown -R appuser:appgroup /app

# Mudar para usuário não-root
USER appuser

# Definir ponto de entrada
ENTRYPOINT ["./load-tester"]

# Labels para metadados
LABEL maintainer="danielencestari" \
      description="Load Tester CLI - Sistema de Teste de Carga em Go" \
      version="1.0.0"
