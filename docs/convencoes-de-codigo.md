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
- A documentação da API é o [Scalar](https://github.com/scalar/scalar), lendo o mesmo
  `openapi.yaml`, em `/docs`. Só a homologação serve essa rota; em produção ela não existe.
- Permissão e dono do recurso são conferidos no handler. O service assume que quem chamou
  pode.

```go
func (h *Handler) DeleteReview(ctx context.Context, req apigen.DeleteReviewRequestObject) (apigen.DeleteReviewResponseObject, error) {
	review, err := h.service.Get(ctx, req.ReviewId)
	if errors.Is(err, ErrReviewNotFound) {
		return apigen.DeleteReview404JSONResponse{Message: "Resenha não encontrada."}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get review %s: %w", req.ReviewId, err)
	}
	if review.AccountID != session.AccountID(ctx) {
		return apigen.DeleteReview403JSONResponse{Message: "Só quem escreveu pode apagar a Resenha."}, nil
	}
	if err := h.service.Delete(ctx, review.ID); err != nil {
		return nil, fmt.Errorf("delete review %s: %w", review.ID, err)
	}
	return apigen.DeleteReview204Response{}, nil
}
```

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

```go
var (
	ErrReviewNotFound      = errors.New("review not found")
	ErrReviewAlreadyExists = errors.New("review already exists")
	ErrInvalidMatchRating  = errors.New("invalid match rating")
)

func (s *Service) Create(ctx context.Context, in CreateInput) (Review, error) {
	if !isValidMatchRating(in.MatchRating) {
		return Review{}, ErrInvalidMatchRating
	}
	review, err := s.queries.InsertReview(ctx, in.toParams())
	if isUniqueViolation(err) {
		return Review{}, ErrReviewAlreadyExists
	}
	if err != nil {
		return Review{}, fmt.Errorf("insert review: %w", err)
	}
	return fromRow(review), nil
}
```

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
- O arquivo fica ao lado do código: `review_service_test.go`.

```go
func TestIsValidMatchRating(t *testing.T) {
	tests := []struct {
		name   string
		rating float64
		want   bool
	}{
		{"aceita meia estrela", 0.5, true},
		{"aceita cinco estrelas", 5, true},
		{"aceita nota em meios", 3.5, true},
		{"recusa zero", 0, false},
		{"recusa acima de cinco", 5.5, false},
		{"recusa nota fora dos meios", 3.2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isValidMatchRating(tt.rating))
		})
	}
}

func TestCreateRecusaSegundaResenhaDaMesmaPartida(t *testing.T) {
	service := newTestService(t)
	input := CreateInput{AccountID: "a1", MatchID: "m1", MatchRating: 4}

	_, err := service.Create(context.Background(), input)
	require.NoError(t, err)

	_, err = service.Create(context.Background(), input)
	assert.ErrorIs(t, err, ErrReviewAlreadyExists)
}
```

## Deploy

- A `api` escuta na porta 8080 do container. O `deploy/compose.yml` liga essa porta à da
  VM de cada ambiente (`deploy/<ambiente>.vars`).
- A configuração entra por variável de ambiente. Segredo entra por arquivo: a variável
  termina em `_FILE` e aponta para `/run/secrets/<nome>` (ex.: `DB_PASSWORD_FILE`).
- Segredo novo: crie `APP_<NOME>` no ambiente do GitHub e declare `<nome>` em minúsculo nos
  `secrets` do `deploy/compose.yml`.

## Comandos

```
golangci-lint run ./...
go build ./...
go test -race ./...
```
