---
name: nova-rota
description: Cria ou altera uma rota da API em Go seguindo o contrato primeiro (openapi.yaml → go generate → handler strict → service → testes). Use quando pedirem endpoint, rota, recurso novo da API ou mudança de request/response.
---

# Nova rota da API

Siga `docs/convencoes-de-codigo.md` (seções Língua, Pastas, HTTP, Erros, Testes e Deploy). Esta skill só põe as etapas em ordem.

## 1. Contrato primeiro

1. Edite `api/openapi.yaml`: caminho, `operationId` em inglês e camelCase (vira o nome do método do handler), parâmetros, corpo e todas as respostas (sucesso, 400, 401, 403, 404, 409 quando fizer sentido).
2. Toda resposta tem `example`. Os testes de tela do frontend usam esses exemplos como API falsa (ADR 0075), então o exemplo precisa parecer dado real.
3. Nome de campo em inglês. Se o termo do domínio ainda não tem "Em código:" no glossário, defina neste PR e avise na descrição.
4. Rode `go generate ./...`. Nunca edite `internal/apigen/` à mão.

## 2. Módulo

A rota pertence a um módulo em `internal/<module>/`. Use a API pública dos outros módulos (`<module>.go`), nunca o `internal/` deles.

- `<module>_handler.go`: implementa o método gerado. Confere sessão, permissão e dono do recurso. Traduz erro sentinela para a resposta do contrato (ex.: `ErrReviewNotFound` → 404). Mensagem para a pessoa em português.
- `<module>_service.go`: regra de negócio. Assume que quem chamou pode. Devolve erro sentinela ou embrulhado com `%w`.
- `internal/db/`: SQL do sqlc, se a rota lê ou grava no banco. Mudança de tabela vira migration em `migrations/` (goose, um arquivo por mudança, com o módulo no nome).
- Ligou algo novo? Registre à mão nos dois `main.go` (`cmd/api`, `cmd/worker`).

## 3. Testes

- Teste em tabela com `t.Run` e nome do caso em português descrevendo a regra.
- Cubra no service: o caminho feliz, cada erro sentinela e cada limite da regra.
- No handler: a tradução de cada erro para o status certo e a checagem de dono.
- Tente quebrar a rota com a lista de ataques da skill `implementar-tarefa` (passo 6): limites, ausência, dependência hostil, repetição e quem não é dono.
- Arquivo ao lado do código: `<module>_service_test.go`.

## 4. Antes do PR

```
golangci-lint run ./...
go build ./...
go test -race ./...
```

- A rota aparece no Scalar da homologação (`/docs`) depois do deploy; não há outra documentação para atualizar.
- Título do PR em Conventional Commits, em português, infinitivo e sem acento: `feat(review): apagar resenha`.

## Não faça

- Regra nova que não está no card, no glossário ou num ADR: pergunte antes.
- Logar e-mail, nome, apelido, texto da pessoa, token ou corpo de requisição (ADR 0070).
