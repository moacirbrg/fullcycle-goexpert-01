# Desafio Client-Server API - Go Expert

Sistema composto por dois serviços em Go que consultam a cotação do dólar (USD-BRL), persistem no banco de dados e salvam em arquivo.

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.21 ou superior
- GCC (necessário para compilar o driver SQLite)

## Como executar

### 1. Iniciar o servidor

```bash
make server
```

O servidor será iniciado na porta **8080** com o endpoint `/cotacao`.

### 2. Executar o cliente

Em outro terminal:

```bash
make client
```

O cliente fará a requisição ao servidor e salvará a cotação no arquivo `cotacao.txt` no formato:

```
Dólar: {valor}
```

### Porta customizada

Para usar uma porta diferente da padrão (8080), passe a variável `PORT`:

```bash
make server PORT=9090
make client PORT=9090
```

### Ajuda

```bash
make help
```

## Funcionamento

### server.go

- Servidor HTTP na porta 8080, endpoint `/cotacao`
- Consome a API de câmbio: `https://economia.awesomeapi.com.br/json/last/USD-BRL`
- Timeout de **200ms** para a chamada à API externa (via `context`)
- Persiste cada cotação em banco **SQLite** (`cotacoes.db`)
- Timeout de **10ms** para persistência no banco (via `context`)
- Retorna o valor do câmbio em JSON: `{"bid": "5.1959"}`
- Loga erros de timeout no console

### client.go

- Faz requisição HTTP ao servidor em `localhost:8080/cotacao`
- Timeout de **300ms** para receber a resposta (via `context`)
- Extrai o campo `bid` da resposta JSON
- Salva a cotação no arquivo `cotacao.txt`
- Loga erros de timeout no console
