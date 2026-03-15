# go-loadtest

**go-loadtest** is a high-performance HTTP load testing and benchmarking CLI tool written in Go, inspired by `wrk` and `vegeta`.

---

## Funcionalidades / Features

- ⚡ **Alta concorrência** — goroutines com fan-out pattern
- 📊 **HDR Histogram** — percentis p50, p75, p90, p95, p99, p99.9
- 🎯 **Zero-allocation hot paths** — `sync.Pool`, `atomic`, buffers pré-alocados
- 📈 **Relatório HTML** — standalone com gráficos de percentis
- 🔧 **Cenários YAML** — múltiplos endpoints com pesos configuráveis
- 🧪 **Benchmark tests** — `go test -bench` com `b.ReportAllocs()`

---

## Instalação / Installation

```bash
git clone https://github.com/williamkoller/go-loadtest.git
cd go-loadtest
make build
# Binary in ./build/go-loadtest
```

Or with `go install`:

```bash
go install github.com/williamkoller/go-loadtest/cmd/loadtest@latest
```

---

## Uso / Usage

### Teste básico GET

```bash
go-loadtest -url http://localhost:8080/api -concurrency 100 -duration 30s
```

### Teste POST com JSON

```bash
go-loadtest \
  -url http://localhost:8080/api \
  -method POST \
  -body '{"key":"value"}' \
  -header "Content-Type: application/json" \
  -concurrency 50 \
  -requests 10000
```

### Cenário YAML com múltiplos endpoints

```bash
go-loadtest -scenario examples/scenario/scenario.yaml -output html
```

### Flags disponíveis

| Flag           | Default   | Descrição                                         |
|----------------|-----------|---------------------------------------------------|
| `-url`         | —         | URL alvo (obrigatório sem `-scenario`)            |
| `-method`      | `GET`     | Método HTTP                                       |
| `-body`        | —         | Corpo da requisição                               |
| `-header`      | —         | Header HTTP `Key: Value` (repetível)              |
| `-concurrency` | `10`      | Número de workers concorrentes                    |
| `-duration`    | —         | Duração do teste (ex: `30s`, `1m`)                |
| `-requests`    | —         | Total de requisições                              |
| `-timeout`     | `30s`     | Timeout por requisição                            |
| `-scenario`    | —         | Arquivo YAML de cenário                           |
| `-output`      | `console` | Formato de saída: `console` ou `html`             |

---

## Exemplo de Output

```
══════════════════════════════════════════════════
 go-loadtest Results
══════════════════════════════════════════════════
 Target:        http://localhost:8080/api
 Duration:      30.00s
 Concurrency:   100
──────────────────────────────────────────────────
 Total Requests:    150,234
 Successful:        149,998 (99.84%)
 Failed:            236 (0.16%)
 Throughput:        5,007.80 req/s
 Data transferred:  45.32 MB
──────────────────────────────────────────────────
 Latency Distribution:
   p50:    1.23ms
   p75:    2.45ms
   p90:    4.12ms
   p95:    6.78ms
   p99:    15.34ms
   p99.9:  45.67ms
   avg:    2.34ms
   min:    0.45ms
   max:    123.45ms
──────────────────────────────────────────────────
 Status Codes:
   [2xx]  149,998
   [4xx]  200
   [5xx]  36
══════════════════════════════════════════════════
```

---

## Cenário YAML

```yaml
name: "API Load Test"
concurrency: 50
duration: "30s"
requests:
  - name: "Get Users"
    method: GET
    url: "http://localhost:8080/api/users"
    headers:
      Authorization: "Bearer token123"
    weight: 60

  - name: "Create User"
    method: POST
    url: "http://localhost:8080/api/users"
    headers:
      Content-Type: "application/json"
    body: '{"name": "test", "email": "test@example.com"}'
    weight: 30

  - name: "Health Check"
    method: GET
    url: "http://localhost:8080/health"
    weight: 10
```

---

## Arquitetura e Decisões de Design

### `sync.Pool`
Buffers de 32KB para leitura de response bodies são gerenciados via `sync.Pool`, eliminando pressão no GC durante testes de alta carga.

### `atomic` operations
O `Collector` usa `sync/atomic` para contadores de requests, erros e bytes, evitando locks desnecessários no hot path de coleta de métricas.

### Connection Pooling
O `http.Transport` é configurado com `MaxIdleConnsPerHost = concurrency * 2`, garantindo que conexões TCP sejam reutilizadas entre requisições.

### HDR Histogram
Um histogram de 10.000 buckets cobre latências de 0–10s com ~2% de erro relativo. Valores são registrados com um único lock, e percentis são calculados por varredura linear dos buckets.

### Fan-out Pattern
O `Runner` cria N goroutines simultaneamente, cada uma com seu próprio `Worker`. Um channel bufferizado de resultados desacopla workers do coletor de métricas.

---

## Makefile

```bash
make build   # Compila o binário em ./build/
make test    # Roda todos os testes com -race
make bench   # Roda benchmarks com -benchmem
make lint    # Roda go vet
make clean   # Remove artefatos
```

---

## Testes e Benchmarks

```bash
# Testes unitários
go test ./... -v -race

# Benchmarks (mostra alocações)
go test ./... -bench=. -benchmem -run=^$

# Benchmark específico do histogram
go test ./internal/stats -bench=BenchmarkHistogramRecord -benchmem
```

---

## Stack

- **Go 1.22+**
- `gopkg.in/yaml.v3` — parsing de cenários YAML
- Apenas stdlib para todo o resto

---

## Contribuição

1. Fork o repositório
2. Crie uma branch (`git checkout -b feature/minha-feature`)
3. Commit suas mudanças (`git commit -m 'Add minha feature'`)
4. Push para a branch (`git push origin feature/minha-feature`)
5. Abra um Pull Request

