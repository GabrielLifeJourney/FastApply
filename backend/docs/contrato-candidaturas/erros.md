# Erros — Contrato de Candidaturas

## 1. Objetivo

Definir um padrão único para respostas de erro da API de candidaturas do FastApply.

Todas as rotas devem utilizar a mesma estrutura de resposta, facilitando o tratamento dos erros pelo Frontend.

## 2. Estrutura padrão

Toda resposta de erro deve seguir este formato:

```json
{
  "erro": {
    "codigo": "CODIGO_DO_ERRO",
    "mensagem": "Descrição do erro."
  }
}
```

### Campos

| Campo | Tipo | Descrição |
|---|---|---|
| `erro.codigo` | string | Código que identifica o tipo de erro. |
| `erro.mensagem` | string | Explicação do motivo da falha. |

## 3. Códigos de erro

### 400 — DADOS_INVALIDOS

Utilizado quando os parâmetros ou a estrutura da requisição são inválidos.

Exemplos:
- Página menor que 1.
- Limite igual a zero.
- Limite superior a 100.
- Parâmetro de consulta com valor inválido.

Resposta:

```json
{
  "erro": {
    "codigo": "DADOS_INVALIDOS",
    "mensagem": "Os parâmetros enviados são inválidos."
  }
}
```

### 401 — NAO_AUTENTICADO

Utilizado quando o usuário não tem uma sessão válida.

Exemplos:
- Sessão ausente.
- Sessão inválida ou encerrada.
- Sessão vencida.

Resposta:

```json
{
  "erro": {
    "codigo": "NAO_AUTENTICADO",
    "mensagem": "É necessário realizar a autenticação."
  }
}
```

### 404 — CANDIDATURA_NAO_ENCONTRADA

Utilizado quando a candidatura solicitada não existe ou não pertence ao usuário autenticado.

Resposta:

```json
{
  "erro": {
    "codigo": "CANDIDATURA_NAO_ENCONTRADA",
    "mensagem": "A candidatura solicitada não foi encontrada."
  }
}
```

O Backend não deve revelar se uma candidatura pertence a outro usuário.

### 409 — CONFLITO

Utilizado quando uma operação entra em conflito com o estado atual do recurso.

Exemplo:
- Uma operação não pode ser concluída devido a uma condição de conflito identificada pelo Backend.

Resposta:

```json
{
  "erro": {
    "codigo": "CONFLITO",
    "mensagem": "A operação não pode ser concluída devido a um conflito."
  }
}
```

### 422 — VALIDACAO_FALHOU

Utilizado quando os dados recebidos possuem estrutura válida, mas não atendem às regras de validação.

Exemplos:
- Empresa vazia.
- Cargo vazio.
- Plataforma não permitida.
- Etapa não permitida.

Resposta:

```json
{
  "erro": {
    "codigo": "VALIDACAO_FALHOU",
    "mensagem": "Um ou mais campos não passaram pela validação."
  }
}
```

### 500 — ERRO_INTERNO

Utilizado quando ocorre uma falha inesperada no servidor.

Resposta:

```json
{
  "erro": {
    "codigo": "ERRO_INTERNO",
    "mensagem": "Ocorreu um erro interno no servidor."
  }
}
```

O Backend não deve expor informações internas, credenciais, detalhes de infraestrutura ou rastros de execução na resposta enviada ao usuário.

## 4. Resumo dos códigos

| HTTP | Código | Descrição |
|---|---|---|
| 400 | `DADOS_INVALIDOS` | Parâmetros ou estrutura inválidos. |
| 401 | `NAO_AUTENTICADO` | Usuário não autenticado. |
| 404 | `CANDIDATURA_NAO_ENCONTRADA` | Recurso inexistente ou sem acesso. |
| 409 | `CONFLITO` | Conflito com o estado atual do recurso. |
| 422 | `VALIDACAO_FALHOU` | Dados não atendem às regras de validação. |
| 500 | `ERRO_INTERNO` | Falha inesperada no servidor. |

## 5. Regras para o Backend

- Utilizar a mesma estrutura JSON em todos os erros.
- Retornar o status HTTP correspondente ao código.
- Não expor informações internas do servidor.
- Não revelar dados de candidaturas de outros usuários.
- Utilizar mensagens claras e objetivas.
- Registrar detalhes técnicos internamente quando necessário, sem expor dados pessoais ou segredos nos logs.

## 6. Regras para o Frontend

- Identificar o erro pelo campo `erro.codigo`.
- Apresentar a mensagem adequada ao usuário.
- Não depender exclusivamente do texto de `erro.mensagem`.
- Tratar erros de autenticação separadamente.
- Não interpretar uma falha de requisição como confirmação de que uma candidatura foi criada ou atualizada.

## 7. Referências

- `openapi.yaml`
- `endpoints.md`
- `schemas.md`
- Issue #4 — Definir o contrato de candidaturas.

## 8. Status

**Proposta em elaboração.**

Os códigos e comportamentos representam a proposta de contrato da Issue #4.

A aprovação formal depende da revisão de uma pessoa do Frontend e uma pessoa do Backend.