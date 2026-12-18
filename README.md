# Leilões com fechamento automático em Go

Sistema de leilões (auction) e lances (bid) com **fechamento automático**: ao criar um leilão, uma **goroutine** é disparada para alterar o status do leilão para fechado (`Completed`) no MongoDB assim que o tempo configurado em `AUCTION_INTERVAL` expira.

## Como funciona

A implementação está em `internal/infra/database/auction/create_auction.go`:

1. `NewAuctionRepository` lê a duração do leilão com `GetAuctionInterval()` (variável `AUCTION_INTERVAL`).
2. `CreateAuction` insere o leilão no MongoDB com status `Active` e em seguida dispara `go ar.closeAuctionWhenExpired(...)`, sem bloquear a requisição.
3. A goroutine dorme até `timestamp de criação + AUCTION_INTERVAL` e então executa um `UpdateOne` alterando o status para `Completed`. O filtro inclui `status: Active`, então um leilão que já estiver fechado não é alterado novamente.

A mesma função `GetAuctionInterval()` é usada pelo repositório de bids (`internal/infra/database/bid/create_bid.go`) para recusar lances após o fim do leilão. Assim o fechamento e a validação de lances usam sempre a mesma duração.

Status do leilão na API:

| Valor | Status |
|---|---|
| `0` | `Active` (aberto) |
| `1` | `Completed` (fechado) |

## Configuração

As variáveis ficam em `cmd/auction/.env` (carregado pela aplicação e pelo Docker Compose):

| Variável | Descrição | Padrão |
|---|---|---|
| `AUCTION_INTERVAL` | Duração do leilão. Após esse tempo ele é fechado automaticamente | `5m` |
| `BATCH_INSERT_INTERVAL` | Intervalo máximo para gravar o lote de lances | `3m` |
| `MAX_BATCH_SIZE` | Quantidade de lances por lote | `5` |
| `MONGODB_URL` | URL de conexão com o MongoDB | - |
| `MONGODB_DB` | Nome do banco | - |

`AUCTION_INTERVAL` aceita o formato do `time.ParseDuration` do Go, por exemplo `30s`, `5m`, `1h30m`. Valor inválido ou vazio usa o padrão de 5 minutos.

Para alterar a duração, edite o `.env` e suba novamente os containers:

```env
AUCTION_INTERVAL=20s
```

## Como executar

Pré-requisito: Docker com Docker Compose.

```bash
docker compose up --build
```

A aplicação sobe na porta **8080** junto com o MongoDB.

Testando o fechamento automático (com `AUCTION_INTERVAL=20s`):

```bash
# 1. cria o leilão (retorna 201)
curl -X POST http://localhost:8080/auction \
  -H 'Content-Type: application/json' \
  -d '{"product_name":"Bicicleta","category":"Esportes","description":"Bicicleta aro 29 seminova","condition":2}'

# 2. lista os leilões abertos (status=0) e copia o "id"
curl "http://localhost:8080/auction?status=0"

# 3. após 20 segundos, o status do leilão passa a ser 1 (Completed)
curl http://localhost:8080/auction/<id>
```

Para finalizar: `docker compose down`.

## Testes automatizados

```bash
docker compose --profile test run --rm --build test
```

Roda `go test ./...` dentro de um container, com um MongoDB real. O teste `TestCreateAuctionClosesAutomaticallyAfterInterval` (`internal/infra/database/auction/create_auction_test.go`):

1. Configura `AUCTION_INTERVAL=2s`.
2. Cria um leilão e verifica que ele está com status `Active`.
3. Aguarda o tempo configurado.
4. Verifica que o status foi alterado automaticamente para `Completed`.

Sem a variável `MONGODB_URL` (ex: `go test ./...` fora do Docker), o teste é ignorado (`skip`).
