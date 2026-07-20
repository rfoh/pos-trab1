# Rate Limiter

Middleware de Rate Limiting em Go que controla o fluxo de requisições de um serviço web, utilizando Redis para persistência e o padrão **Strategy** para a camada de armazenamento.

## Funcionalidades

- **Limitação por IP** — restringe requisições por segundo de um único endereço IP.
- **Limitação por Token** — restringe requisições por segundo via header `API_KEY`.
- **Regra de Ouro (Token > IP)** — quando um token está presente, seu limite sobrepõe o limite por IP.
- **Bloqueio configurável** — clientes que excedem o limite ficam bloqueados por um período definido; após a expiração, a janela de contador é reiniciada.
- **Padrão Strategy** — a persistência é abstraída por uma interface; troque o Redis por qualquer outro backend sem alterar a lógica de negócio.
- **Desacoplamento** — lógica do limiter completamente separada do middleware HTTP.

## Estrutura do Projeto

```
.
├── cmd/server/             # Ponto de entrada da aplicação
├── internal/
│   ├── config/             # Carregamento de configuração (env vars / .env)
│   ├── limiter/            # Lógica de negócio do rate limiter
│   ├── middleware/         # Middleware HTTP (envolve o limiter)
│   └── storage/
│       ├── storage.go      # Interface (Strategy Pattern)
│       ├── redis.go        # Implementação Redis (produção)
│       └── memory.go       # Implementação em memória (testes)
├── .env.example
├── Dockerfile
└── docker-compose.yaml
```

## Configuração

Todas as configurações são feitas via variáveis de ambiente ou arquivo `.env` na raiz:

| Variável                | Descrição                                        | Padrão        |
|-------------------------|--------------------------------------------------|---------------|
| `RATE_LIMIT_IP`         | Máximo de requisições/segundo por IP             | `10`          |
| `RATE_LIMIT_TOKEN`      | Máximo de requisições/segundo por Token          | `100`         |
| `BLOCK_DURATION_SECONDS`| Duração do bloqueio em segundos após excesso     | `300` (5 min) |
| `REDIS_ADDR`            | Endereço do Redis                                | `localhost:6379` |
| `REDIS_PASSWORD`        | Senha do Redis                                   | _(vazio)_     |
| `REDIS_DB`              | Índice do banco Redis                            | `0`           |
| `SERVER_PORT`           | Porta do servidor HTTP                           | `8080`        |

Copie o arquivo de exemplo e ajuste conforme necessário:

```bash
cp .env.example .env
```

## Executar com Docker Compose

```bash
docker compose up --build
```

A aplicação sobe na porta **8080** e o Redis na porta **6379**.

## Executar Testes

Os testes utilizam a implementação em memória (`MemoryStorage`) e **não requerem Redis ou Docker**:

```bash
go test ./... -v
```

## Exemplos de Uso

### Requisição por IP (sem token)

```bash
curl http://localhost:8080/
```

### Requisição com Token (limite do token se aplica)

```bash
curl -H "API_KEY: meu-token-secreto" http://localhost:8080/
```

### Resposta de bloqueio (HTTP 429)

```
HTTP/1.1 429 Too Many Requests
Content-Type: text/plain; charset=utf-8

you have reached the maximum number of requests or actions allowed within a certain time frame
```

## Trocar o Backend de Persistência (Strategy Pattern)

A camada de armazenamento implementa a interface `storage.Storage`:

```go
type Storage interface {
    Increment(ctx context.Context, key string, window time.Duration) (int64, error)
    IsBlocked(ctx context.Context, key string) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    Reset(ctx context.Context, key string) error
}
```

Para usar outro backend (ex: Memcached, PostgreSQL, DynamoDB):

1. Crie um novo tipo que implemente `storage.Storage`.
2. Instancie-o em `cmd/server/main.go` no lugar de `storage.NewRedisStorage(...)`.

Nenhuma alteração na lógica do limiter ou do middleware é necessária.
