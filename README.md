# EBANX - API de contas

API HTTP em Go com os endpoints `POST /reset`, `GET /balance` e `POST /event` (deposit, withdraw e transfer).

## Como rodar

Requisito: Go 1.23 ou superior.

```sh
cd api
go run ./cmd/api
```

O servidor sobe na porta `8080`. Para usar outra porta, defina a variável de ambiente `PORT`.

## Como testar

```sh
cd api
go test ./...
```

## Estrutura

```
api/
├── cmd/api/            ponto de entrada: monta as dependências e sobe o servidor
└── internal/
    ├── domain/         entidade Account e regras de saldo
    ├── application/    casos de uso (AccountService) e a porta AccountRepository
    └── adapters/
        ├── http/       rotas, conversão de requisição/resposta e de erros
        └── memory/     repositório em memória
```

As dependências apontam para dentro: `adapters` → `application` → `domain`. A regra de negócio não conhece HTTP nem o armazenamento.

## Decisões

- **Armazenamento em memória.** As contas ficam num map, sem persistência.
- **Concorrência.** Toda leitura e gravação de um caso de uso acontece sob um único mutex no `AccountService`, então as operações nunca se intercalam e nenhuma requisição vê uma transferência pela metade. O mutex fica no service, e não no repositório, porque o que precisa ser atômico é a operação inteira (ler, validar, gravar).
- **Transferência atômica.** Tudo o que pode falhar é verificado antes da primeira gravação. A transferência ou é recusada sem alterar nada, ou é concluída por inteiro.
- **Consultas sem efeito colateral.** `GET /balance` apenas lê o estado.
- **Destino criado automaticamente.** Depósito e transferência criam a conta de destino se ela não existir.
- **Tipos.** IDs de conta são strings e valores são inteiros.
- **Valores inválidos.** `amount` precisa ser maior que zero e os IDs de conta usados pelo evento (`origin` e/ou `destination`) não podem ser vazios. As regras ficam no domínio (`domain.ValidateAmount` e `domain.ValidateAccountID`) e são aplicadas antes de qualquer leitura ou gravação.
- **Transferência para a própria conta.** É recusada. A especificação não trata desse caso, e aceitá-la geraria uma resposta incoerente, com a mesma conta aparecendo com dois saldos diferentes em `origin` e `destination`.
- **Saldo insuficiente.** Saque e transferência são recusados quando o valor é maior que o saldo. Sacar o saldo inteiro é permitido. A regra fica em `Account.Withdraw`.
- **Erros.** Em todo erro, o status HTTP indica o tipo do erro e o corpo é sempre `0`.

  | Situação | Resposta |
  |---|---|
  | Conta inexistente | `404 0` |
  | Valor inválido, ID de conta vazio no evento, transferência para a própria conta, JSON malformado ou tipo de evento desconhecido | `400 0` |
  | Saldo insuficiente | `422 0` (a requisição é válida, mas viola uma regra de negócio) |

  A tradução de erro para status fica num único lugar (`statusFor`, no adaptador HTTP).
