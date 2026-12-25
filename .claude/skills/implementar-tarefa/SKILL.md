---
name: implementar-tarefa
description: Implementa uma issue do Kanban (Tarefa ou Bug) do começo ao PR - lê a issue, escreve antes os testes dos critérios, implementa com as skills do repo, valida e abre o PR com Closes. Use quando pedirem para implementar, fazer ou pegar uma issue ou card (por exemplo, "implementa a #12").
---

# Implementar tarefa

Segue o fluxo do `CONTRIBUTING.md` da organização. As skills do repo dizem como fazer cada parte; esta diz a ordem e garante que o PR prova o que a issue pede.

## 1. Ler a issue

```
gh issue view <número> --comments
```

- **Tarefa**: "O que resolve", "Critérios de teste" e "Pontos de atenção".
- **Bug**: "O que aconteceu", "O que era para acontecer" e "Como reproduzir". O critério de teste é o teste que reproduz o bug.
- Leia os ADRs citados e os termos no glossário.
- Critério vago, contraditório ou ausente: pare e pergunte antes de escrever código.

## 2. Branch

A partir da `develop` atualizada, com o tipo e um resumo curto: `feat/<resumo>` ou `fix/<resumo>`.

```
git fetch origin && git switch -c feat/<resumo> origin/develop
```

## 3. Contrato da API

- Este repo é o dono do contrato. Rota nova ou alterada: skill `nova-rota`, com `example` em toda resposta, porque o front testa em cima deles.

## 4. Testes antes

Classifique cada linha de "Critérios de teste":

- Critério de regra: teste unitário (teste em tabela com `t.Run`, ao lado do código (`<module>_service_test.go`)), com o nome igual ao critério.
- Critério que descreve o que a pessoa vê na web ou no app não se testa aqui: é do `frontend` (skill `teste-de-tela`) ou do `mobile` (skill `implementar-tarefa` de lá). Avise na issue que essa parte fica para lá.
- Rode e confirme que falham pelo motivo certo.
- **Nunca afrouxe um critério para o teste passar.** Se o critério estiver errado, pare e pergunte.

## 5. Implementar

- Rota nova ou alterada: skill `nova-rota`.
- Só o que a issue pede. Regra nova que não está na issue, no glossário ou num ADR: pergunte.

## 6. Atacar

Antes de dar por pronto, tente quebrar o que mudou e transforme em teste o que valer a pena:

- limites (zero, negativo, máximo, máximo + 1, texto vazio e gigante);
- ausência (campo nulo, lista vazia, recurso que não existe);
- dependência hostil (500, 429, timeout, JSON cortado);
- repetição e concorrência (a mesma ação duas vezes, ao mesmo tempo, com a chave de repetição do ADR 0062);
- quem não é dono tentando ler, mudar ou apagar.

## 7. Validar

```
golangci-lint run ./...
go build ./...
go test -race ./...
```

Confira cada item de "Pontos de atenção" e diga no PR como foi tratado.

## 8. Subir

1. Mostre o diff e o título do PR, em Conventional Commits, português, infinitivo e sem acento (`feat(review): apagar resenha`). **Espere o "pode subir".**
2. Commit, push e PR para a `develop`, com `Closes #<número>` na descrição e os critérios marcados.
3. O Kanban move o card para **Em revisão** sozinho. O merge é de quem aprova.
