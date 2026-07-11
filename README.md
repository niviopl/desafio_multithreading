# Desafio Multithreading — Busca de CEP

Aplicação em Go que consulta um CEP simultaneamente em duas APIs
(**BrasilAPI** e **ViaCEP**) e exibe no terminal o resultado da que
responder primeiro, descartando a mais lenta.

## APIs utilizadas

- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

## Como funciona

1. As duas APIs são chamadas em paralelo, cada uma em sua própria goroutine
   (`internal/cep/race.go`).
2. Os resultados são enviados para um channel compartilhado; a função
   `Race` usa `select` para retornar assim que o **primeiro resultado
   bem-sucedido** chega, ignorando a resposta mais lenta (que continua
   rodando em background até terminar, sem bloquear o programa).
3. Se a resposta mais rápida vier com erro, a corrida continua aguardando
   a próxima resposta dentro do prazo.
4. Um `context.WithTimeout` de **1 segundo** limita toda a operação. Se
   nenhuma API responder a tempo, um erro de timeout é exibido.
5. Um `sync.WaitGroup` garante que o channel seja fechado (e a goroutine
   auxiliar finalizada) somente depois que todas as chamadas HTTP
   terminarem, evitando vazamento de goroutines.

## Estrutura do projeto

```
.
├── main.go                      # CLI: parseia o CEP, dispara a corrida e imprime o resultado
├── internal/cep/
│   ├── cep.go                   # Address, interface Client, validação/normalização de CEP
│   ├── brasilapi.go             # Client da BrasilAPI
│   ├── viacep.go                # Client do ViaCEP
│   ├── race.go                  # Corrida concorrente entre clients (goroutines/WaitGroup/channels/select)
│   ├── race_test.go             # Testes da corrida com clients falsos (sem rede)
│   ├── brasilapi_test.go        # Testes do client BrasilAPI com httptest
│   └── viacep_test.go           # Testes do client ViaCEP com httptest
└── go.mod
```

## Pré-requisitos

- Go 1.21+ instalado (`go version`)
- Conexão com a internet (para a execução real; os testes automatizados
  não dependem de rede, pois usam `httptest`)

## Como executar

```bash
go run . <CEP>
```

Exemplo:

```bash
go run . 01310930
```

Saída esperada (o vencedor pode variar a cada execução):

```
API vencedora: BrasilAPI (187ms)
CEP:           01310930
Logradouro:    Avenida Paulista
Bairro:        Bela Vista
Cidade:        São Paulo
UF:            SP
```

O CEP pode ser informado com ou sem formatação (`01310930` ou
`01310-930`).

### Buildando um binário

```bash
go build -o desafio-multithreading .
./desafio-multithreading 01310930
```

### Timeout

Se nenhuma das duas APIs responder em até 1 segundo, o programa encerra
com uma mensagem de erro, por exemplo:

```
Erro: timeout: context deadline exceeded (após 1s)
```

## Como testar

Rodar toda a suíte de testes:

```bash
go test ./...
```

Com detecção de data races (recomendado, já que o projeto é concorrente):

```bash
go test -race ./...
```

Com cobertura:

```bash
go test -race -cover ./...
```

### O que os testes cobrem

- `TestRace_ReturnsFastestSuccess`: garante que a resposta mais rápida
  vence e a mais lenta é descartada.
- `TestRace_FallsBackWhenFastestFails`: se a resposta mais rápida falhar,
  a corrida deve aguardar a próxima resposta bem-sucedida.
- `TestRace_TimeoutWhenAllTooSlow`: se nenhuma API responder a tempo, o
  erro de timeout do `context` é retornado.
- `TestRace_AllClientsFail`: se todas as APIs falharem, um erro é
  retornado.
- `TestBrasilAPIClient_Fetch` / `TestViaCEPClient_Fetch`: validam o
  parsing e a normalização de cada resposta usando um servidor HTTP de
  teste (`httptest`), sem depender das APIs reais.
