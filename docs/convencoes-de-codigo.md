# Convenções de código: backend

Regras do dia a dia do Go. As decisões estão no ADR 0069 (pastas e módulos), no ADR 0075
(testes e lint) e no ADR 0076 (língua e HTTP). Na dúvida, siga o
[Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).

## Língua

- Código em inglês: pacotes, tipos, funções, colunas e campos do `openapi.yaml`.
- Português só no que a pessoa vê (e-mails, mensagens de erro da API) e no nome dos testes.
- O nome em inglês de cada termo do domínio está no glossário ("Em código:"). Se o termo
  ainda não tiver, este PR define e registra.

## Pastas

```
cmd/api/main.go          # monta os módulos e sobe o HTTP
cmd/worker/main.go       # monta os módulos e registra as tarefas
api/openapi.yaml         # o contrato, fonte do código gerado
internal/
  platform/              # banco, fila, config, log, sessão, middleware
  apigen/                # gerado pelo oapi-codegen, nunca editado à mão
  <module>/              # prediction, review, catalog...
    <module>.go          # API pública do módulo: tipos e interface
    <module>_service.go
    <module>_handler.go
    <module>_jobs.go
    internal/db/         # SQL (sqlc), visível só para o próprio módulo
migrations/              # goose, um arquivo por mudança, com o módulo no nome
```

- Um módulo só usa outro pela API pública (`<module>.go`). O `internal/` garante isso.
- A ligação entre módulos é feita à mão nos dois `main.go`, sem framework de injeção.

## HTTP

- O handler implementa a interface strict gerada do `openapi.yaml` (oapi-codegen + `net/http`).
- Mudou a rota? Primeiro o `openapi.yaml`, depois `go generate`, depois o handler.
- Permissão e dono do recurso são conferidos no handler. O service assume que quem chamou
  pode.

## Erros

| O chamador precisa reconhecer o erro? | Mensagem | Use |
| --- | --- | --- |
| Não | fixa | `errors.New` |
| Não | com contexto | `fmt.Errorf` |
| Sim | fixa | `var ErrPredictionClosed = errors.New("prediction closed")` |
| Sim | com contexto | tipo próprio que implementa `error` |

- Ao repassar, embrulhe com contexto: `fmt.Errorf("save prediction: %w", err)`.
- Mensagem em minúsculo e sem ponto final.
- Trate o erro uma vez só: ou loga, ou devolve, nunca os dois.
- Nada de `panic` fora do `main`.

## Estilo

- `context.Context` é sempre o primeiro parâmetro.
- Prefira valor a ponteiro. Use ponteiro só se precisar alterar o valor ou distinguir "vazio"
  de "zero".
- Sem variável global mutável e sem `init()`. A configuração entra pelo construtor.
- Nenhuma goroutine sem dono: quem cria espera ela terminar ou a cancela pelo contexto.
- Sai cedo com `if err != nil { return ... }`, sem `else` depois de `return`.
- Complexidade de até 10 por função (`gocyclo`), como aviso.

## Logs

- `slog` em JSON, com o logger da requisição quando houver.
- Nunca vão para o log: e-mail, nome, apelido, texto escrito pela pessoa, tokens, códigos
  de entrada ou corpo de requisição (ADR 0070). Só o `account_id` identifica a pessoa.

## Testes

- `testing` + `testify`. Use `require` para erro e para o que impede o teste de continuar, e
  `assert` para o resto.
- Testes em tabela com `t.Run`. O nome do caso vem em português e descreve a regra:
  `t.Run("calcula 3 pontos quando acerta o placar", ...)`.
- Limpe recursos com `t.Cleanup`, não com `defer`.
- O arquivo fica ao lado do código: `prediction_service_test.go`.

## Comandos

```
golangci-lint run ./...
go build ./...
go test -race ./...
```
