# Desafio 2 - Multithreading e APIs

Aplicacao CLI em Go que consulta um CEP simultaneamente na BrasilAPI e no ViaCEP. A primeira API que retornar um endereco valido vence a corrida, tem seus dados exibidos no terminal e a resposta mais lenta e descartada.

O timeout global da busca e de 1 segundo.

## APIs consultadas

- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

## Requisitos atendidos

- Requisicoes paralelas usando goroutines.
- Corrida entre as duas APIs usando channel e `select`.
- Saida no terminal com os dados do endereco e a API vencedora.
- Timeout de 1 segundo usando `context.WithTimeout`.
- Tratamento de CEP invalido, HTTP diferente de sucesso e respostas sem endereco.

## Estrutura

```text
.
├── .tool-versions
├── go.mod
├── main.go
├── internal
│   ├── address
│   │   └── address.go
│   ├── cep
│   │   ├── cep.go
│   │   └── cep_test.go
│   ├── client
│   │   └── client.go
│   └── race
│       ├── race.go
│       └── race_test.go
└── README.md
```

- `main.go`: entrada da CLI e orquestracao.
- `internal/cep`: normalizacao e validacao do CEP.
- `internal/client`: chamadas HTTP para BrasilAPI e ViaCEP.
- `internal/race`: concorrencia com goroutines, channel e `select`.
- `internal/address`: modelo de endereco e formatacao da saida.

## Requisitos

- Go 1.22.1
- Opcional: `asdf`, usando a versao configurada no arquivo `.tool-versions`

Para instalar a versao configurada pelo `asdf`:

```bash
asdf install
```

## Como rodar

Na raiz deste projeto, execute:

```bash
go run . 01001000
```

Tambem funciona com CEP usando mascara:

```bash
go run . 01001-000
```

## Saida esperada

Exemplo de sucesso:

```text
API vencedora: ViaCEP
CEP: 01001000
Logradouro: Praca da Se
Bairro: Se
Cidade: Sao Paulo
UF: SP
```

Como a resposta depende da latencia da rede, a API vencedora pode variar entre execucoes.

Exemplo de timeout:

```text
erro: timeout: nenhuma API respondeu em 1s
```

## Como testar

Execute:

```bash
go test ./...
```

Os testes usam um transporte HTTP fake em memoria, entao nao dependem da internet.

## Build

Para gerar um binario:

```bash
go build -o cep-race .
./cep-race 01001000
```

## Entrega

- Repositorio unico.
- Codigo na branch `main`.
- README com instrucoes para executar e testar a aplicacao.
