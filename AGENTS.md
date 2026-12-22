# AGENTS.md

Orientação para agentes de IA (e pessoas) neste repositório. As regras gerais estão no
[CONTRIBUTING da organização](https://github.com/ResenhaCorp/.github/blob/main/CONTRIBUTING.md).

## Stack

- Go (`api` e `worker`), `openapi.yaml`, migrações e e-mails em React Email.
- Lint: `golangci-lint run ./...`. Build: `go build ./...`. Testes: `go test -race ./...`.
- Teste ao lado do código (`review_service_test.go`), com `testing` + `testify/require` e testes em tabela.
- Logs em `slog` JSON. Nunca logar e-mail, nome, apelido, texto do usuário, token ou corpo de requisição: só o `account_id` identifica a pessoa.

## Regras

- Branch curta a partir da `develop`; PR para a `develop`. Nunca push direto na `develop` nem na `main`.
- Commits e título do PR em Conventional Commits, português, infinitivo: `feat(palpite): calcular pontos`.
- Código em inglês (nomes, arquivos, colunas, campos da API); português só no texto para o usuário e no nome dos testes.
- Siga o `docs/convencoes-de-codigo.md` deste repositório.
- Rodar lint, tipos, build e testes antes de abrir o PR. O SonarQube exige 80% de cobertura no código novo.
- Nenhum segredo no repositório, nem em exemplo ou teste.

## Nunca

- Ler `.env`, chave, token ou qualquer segredo, nem para conferir. Se precisar de um valor, pergunte.
- Rodar teste ou script contra a homologação ou a produção. Teste usa API falsa e banco local.
- Aprovar PR, fazer merge ou criar tag `v*` (a tag publica em produção).
- Commitar ou fazer push sem a pessoa pedir.
- Afrouxar, pular ou apagar teste para o CI passar. Desligar ou pular hooks e checks.
- Criar regra de negócio que não está na issue, no glossário ou num ADR. Pergunte antes.
- Entrar na VM ou mexer nos containers fora do deploy. Mudança na VM passa por PR no `infra`.

## Datasets

- Mudança em `datasets/` ou num `esperado.json` precisa ser avisada na descrição do PR e
  levar a label `datasets`: exige 2 aprovações humanas.
