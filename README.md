# CloudRun — Consulta de CEP e Temperatura

API REST desenvolvida em Go que, a partir de um CEP, retorna a temperatura atual da cidade correspondente em três escalas (Celsius, Fahrenheit e Kelvin).

## Como funciona

1. O cliente informa um CEP no endpoint `GET /cep/{cep}`
2. O servidor consulta o **ViaCEP** para obter o endereço (cidade e estado)
3. Com a cidade, consulta a API de geocoding e forecast do **Open-Meteo** para obter a temperatura atual
4. Retorna o resultado em JSON:

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

### Códigos de retorno

| Status | Situação |
|--------|----------|
| `200` | CEP válido e encontrado — JSON com as temperaturas |
| `404` | CEP com formato válido, mas inexistente na base do ViaCEP (`"can not find zipcode"`) |
| `422` | CEP inválido (não possui 8 dígitos ou contém caracteres inválidos — `"invalid zipcode"`) |
| `500` | Erro interno inesperado |

## Serviço em produção (Google Cloud Run)

**URL:** https://goexpert-labs-596283017930.southamerica-east1.run.app

Exemplo de consulta:

```bash
curl https://goexpert-labs-596283017930.southamerica-east1.run.app/cep/01310100
```

## Estrutura do projeto

```
CloudRun/
├── server/
│   ├── server.go        # API REST (handlers e integrações ViaCEP/Open-Meteo)
│   └── server_test.go   # testes automatizados
├── Dockerfile           # build da imagem do servidor
├── go.mod
└── README.md
```

### Testes automatizados

Os testes em `server/server_test.go` cobrem as conversões de temperatura, a validação de CEP e os cenários de resposta da API (200, 404 e 422). Os testes de CEP válido/inexistente realizam chamadas reais às APIs externas (ViaCEP e Open-Meteo), portanto requerem conexão com a internet.

Na raiz do projeto:

```bash
go test ./... -v
```

Ou dentro da pasta `server/`:

```bash
go test -v
```

### Aplicação via Docker

**Build da imagem:**

```bash
docker build -t cloudrun-server .
```

**Execução do servidor (porta 8080):**

```bash
docker run -p 8080:8080 cloudrun-server
```

**Teste da API localmente:**

```bash
curl http://localhost:8080/cep/01310100
```
