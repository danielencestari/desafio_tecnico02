# 🚀 Load Tester - Sistema de Teste de Carga

Um sistema CLI em Go para realizar testes de carga em serviços web com relatórios detalhados em JSON.

## 📋 Características

- ⚡ **Concorrência Configurável**: Controle total sobre o número de requests simultâneos
- 📊 **Métricas Detalhadas**: Estatísticas completas incluindo percentis P50, P95, P99
- 🐳 **Docker Ready**: Containerização com multi-stage build otimizado
- 📄 **Relatórios JSON**: Relatórios estruturados salvos automaticamente
- 🛡️ **Thread-Safe**: Coleta de métricas segura para concorrência
- ✅ **Testado**: Cobertura de testes unitários extensiva

## 🎯 Funcionalidades

### Entrada de Parâmetros CLI
- `--url`: URL do serviço a ser testado
- `--requests`: Número total de requests
- `--concurrency`: Número de chamadas simultâneas

### Relatório Gerado
- Tempo total de execução
- Quantidade total de requests realizados
- Requests bem-sucedidos vs. falharam
- Distribuição de códigos de status HTTP
- Estatísticas de tempo de resposta (média, min, max)
- Percentis P50, P95, P99
- Requests por segundo

## 🚀 Instalação e Uso

### Compilação Local

```bash
# Clonar o repositório
git clone https://github.com/danielencestari/desafio_tecnico02.git
cd desafio_tecnico02

# Compilar
go build -o load-tester cmd/main.go

# Executar
./load-tester --url=http://google.com --requests=1000 --concurrency=10
```

### Usando Docker

```bash
# Construir a imagem
docker build -t load-tester .

# Executar
docker run load-tester --url=http://google.com --requests=1000 --concurrency=10

# Com volume para salvar relatórios
docker run -v $(pwd)/reports:/app/reports load-tester --url=http://google.com --requests=1000 --concurrency=10
```

### Docker Compose (com servidor de teste)

```bash
# Subir servidor de teste e executar load test
docker-compose up

# Apenas o servidor de teste
docker-compose up test-server
```

## 📊 Exemplo de Saída

```
🚀 Iniciando teste de carga...
📍 URL: http://httpbin.org/get
📊 Requests: 1000
⚡ Concorrência: 10
⏱️  Timeout por request: 30s

📈 Progresso: 100/1000 requests executados
📈 Progresso: 200/1000 requests executados
...
✅ Teste concluído!

📊 RELATÓRIO DE TESTE DE CARGA
================================

🎯 Configuração do Teste:
   URL: http://httpbin.org/get
   Total de Requests: 1000
   Concorrência: 10
   Duração Total: 15.234s

📈 Resultados Gerais:
   Requests Executados: 1000
   Requests Bem-sucedidos: 950 (95.0%)
   Requests Falharam: 50 (5.0%)
   Requests por Segundo: 65.64

📋 Distribuição de Status Codes:
   200 OK: 950 (95.0%)
   500 Internal Server Error: 30 (3.0%)
   404 Not Found: 20 (2.0%)

⏱️  Estatísticas de Tempo de Resposta:
   Média: 152ms
   Mínimo: 45ms
   Máximo: 2.1s
   P50 (Mediana): 134ms
   P95: 456ms
   P99: 1.2s

💾 Relatório completo salvo em: load_test_report_2025-01-27_14-30-45.json
```

## 📄 Exemplo de Relatório JSON

```json
{
  "config": {
    "url": "http://httpbin.org/get",
    "requests": 1000,
    "concurrency": 10
  },
  "start_time": "2025-01-27T14:30:45Z",
  "end_time": "2025-01-27T14:31:00Z",
  "total_duration_ms": 15234,
  "total_requests": 1000,
  "successful_requests": 950,
  "failed_requests": 50,
  "status_code_distribution": {
    "200": 950,
    "404": 20,
    "500": 30
  },
  "statistics": {
    "average_response_time_ms": 152,
    "min_response_time_ms": 45,
    "max_response_time_ms": 2100,
    "requests_per_second": 65.64,
    "percentiles": {
      "p50_ms": 134,
      "p95_ms": 456,
      "p99_ms": 1200
    }
  }
}
```

## 🏗️ Arquitetura

### Estrutura do Projeto

```
load-tester/
├── cmd/
│   └── main.go              # Entry point da aplicação
├── internal/
│   ├── cli/                 # Parser de argumentos CLI
│   │   └── parser.go
│   ├── client/              # Cliente HTTP
│   │   └── http_client.go
│   ├── tester/              # Engine de teste de carga
│   │   └── load_tester.go
│   ├── metrics/             # Coleta de métricas
│   │   └── collector.go
│   └── report/              # Geração de relatórios
│       └── generator.go
├── pkg/
│   └── models/              # Estruturas de dados
│       └── types.go
├── tests/
│   └── unit/                # Testes unitários
├── Dockerfile               # Containerização
├── docker-compose.yml       # Orquestração
└── README.md
```

### Componentes Principais

1. **CLI Parser** (`internal/cli/`): Parsing e validação de argumentos
2. **HTTP Client** (`internal/client/`): Cliente HTTP otimizado com connection pooling
3. **Load Tester** (`internal/tester/`): Engine principal usando worker pool pattern
4. **Metrics Collector** (`internal/metrics/`): Coleta thread-safe de métricas
5. **Report Generator** (`internal/report/`): Geração de relatórios JSON e console

## 🧪 Testes

```bash
# Executar testes unitários
go test ./tests/unit/... -v

# Verificar cobertura
go test ./tests/unit/... -cover

# Executar com detecção de race conditions
go test ./tests/unit/... -race
```

## 🎓 Conceitos de Aprendizado Demonstrados

### Concorrência em Go
- **Goroutines**: Workers concorrentes para requests HTTP
- **Channels**: Comunicação entre goroutines (jobs e results)
- **WaitGroups**: Sincronização de goroutines
- **Mutex**: Thread-safety na coleta de métricas

### Patterns de Design
- **Worker Pool**: Distribuição eficiente de trabalho
- **Producer-Consumer**: Separação entre geração e processamento
- **Clean Architecture**: Separação clara de responsabilidades

### Performance e Otimização
- **Connection Pooling**: Reutilização de conexões HTTP
- **Context Cancellation**: Cancelamento graceful
- **Memory Efficiency**: Estruturas de dados otimizadas

## ⚙️ Configurações Técnicas

- **Timeout por Request**: 30 segundos
- **Pool de Conexões**: 100 conexões idle por host
- **Limites de Validação**:
  - Máximo 1.000.000 requests
  - Máximo 1.000 workers concorrentes
  - Concorrência não pode exceder número de requests

## 🐳 Docker

### Multi-Stage Build
- **Stage 1**: Build em Go 1.21 Alpine
- **Stage 2**: Runtime em Alpine minimal
- **Otimizações**: Binário estático, usuário não-root, certificados CA

### Segurança
- Usuário não-root (appuser:appgroup)
- Binário estático sem dependências externas
- Imagem minimal Alpine

## 📝 Validações

### CLI
- URL deve ser HTTP ou HTTPS válida
- Requests deve ser > 0 e <= 1.000.000
- Concorrência deve ser > 0 e <= requests e <= 1.000

### HTTP
- Timeout de 30s por request
- User-Agent identificando o load tester
- Fechamento adequado de recursos

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para detalhes.

## 👨‍💻 Autor

**Daniel Encestari**
- GitHub: [@danielencestari](https://github.com/danielencestari)

---

⭐ Se este projeto foi útil para você, considere dar uma estrela no GitHub!
