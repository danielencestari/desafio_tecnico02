# Load Tester

Sistema CLI em Go para testes de carga em serviços web.

## Como usar

### Compilar e executar
```bash
go build -o load-tester cmd/main.go
./load-tester --url=http://google.com --requests=1000 --concurrency=10
```

### Usar com Docker
```bash
docker build -t load-tester .
docker run load-tester --url=http://google.com --requests=1000 --concurrency=10
```

## Parâmetros

- `--url`: URL do serviço a ser testado
- `--requests`: Número total de requests  
- `--concurrency`: Número de chamadas simultâneas

## Relatório

O sistema gera um relatório com:
- Tempo total de execução
- Quantidade de requests realizados
- Requests bem-sucedidos vs falharam  
- Distribuição de códigos de status HTTP
- Estatísticas de tempo de resposta
- Percentis P50, P95, P99

O relatório é salvo em arquivo JSON e exibido no console.

## Exemplo de uso

```bash
./load-tester --url=http://httpbin.org/get --requests=100 --concurrency=10
```

Saída:
```
📊 RELATÓRIO DE TESTE DE CARGA
================================

🎯 Configuração do Teste:
   URL: http://httpbin.org/get
   Total de Requests: 100
   Concorrência: 10
   Duração Total: 2.5s

📈 Resultados Gerais:
   Requests Executados: 100
   Requests Bem-sucedidos: 95 (95.0%)
   Requests Falharam: 5 (5.0%)

📋 Distribuição de Status Codes:
   200 OK: 95 (95.0%)
   500 Internal Server Error: 5 (5.0%)

⏱️  Estatísticas de Tempo de Resposta:
   Média: 152ms
   P50 (Mediana): 134ms
   P95: 456ms
   P99: 1.2s

💾 Relatório salvo em: load_test_report_2025-01-27_14-30-45.json
```

## Testes

```bash
go test ./tests/unit/... -v
```

## Estrutura do projeto

```
load-tester/
├── cmd/main.go              # Aplicação principal
├── internal/
│   ├── cli/                 # Parser CLI
│   ├── client/              # Cliente HTTP
│   ├── tester/              # Engine de teste
│   ├── metrics/             # Coleta de métricas
│   └── report/              # Geração de relatórios
├── pkg/models/              # Estruturas de dados
├── tests/unit/              # Testes unitários
└── Dockerfile               # Containerização
```
