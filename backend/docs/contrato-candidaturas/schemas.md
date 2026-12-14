# Schemas — Contrato de Candidaturas

## 1. Objetivo

Documentar as estruturas de dados utilizadas nas operações de candidaturas da API FastApply.

A referência principal é o arquivo `frontend/src/dominio/tipos.ts`, complementado pelo contrato técnico `openapi.yaml`.

## 2. Etapa

Representa a situação atual de uma candidatura.

Tipo: `string`

Valores permitidos:

| Valor | Significado |
|---|---|
| `enviada` | Candidatura enviada. |
| `triagem` | Em análise inicial. |
| `tecnica` | Em processo técnico. |
| `final` | Etapa final do processo seletivo. |
| `oferta` | Empresa realizou uma oferta. |
| `recusada` | Candidatura recusada. |

A etapa inicial de uma nova candidatura é `enviada`.

## 3. Plataforma

Representa a plataforma utilizada para realizar a candidatura.

Tipo: `string`

Valores permitidos:

- `LinkedIn`
- `Gupy`
- `Ashby`
- `Greenhouse`
- `Lever`

## 4. Passo

Representa uma alteração registrada no histórico de etapas.

| Campo | Tipo | Descrição |
|---|---|---|
| `etapa` | Etapa | Etapa registrada. |
| `em` | integer (int64) | Data e hora do registro em milissegundos Unix. |

Exemplo:

```json
{
  "etapa": "triagem",
  "em": 1797000000000
}
```

## 5. Candidatura

Representa uma candidatura completa no sistema.

| Campo | Tipo | Descrição |
|---|---|---|
| `id` | string | Identificador único gerado pelo Backend. |
| `empresa` | string | Nome da empresa. |
| `cargo` | string | Nome do cargo. |
| `plataforma` | Plataforma | Plataforma da candidatura. |
| `etapa` | Etapa | Etapa atual do processo seletivo. |
| `aderencia` | number | Indicador de aderência da candidatura. |
| `salario` | string ou null | Informação salarial, quando disponível. |
| `palavras` | string[] | Lista de palavras relacionadas à candidatura. |
| `historico` | Passo[] | Histórico de alterações de etapa. |
| `enviadaEm` | integer (int64) | Data de envio em milissegundos Unix. |
| `atualizadaEm` | integer (int64) | Data da última atualização em milissegundos Unix. |
| `peloRobo` | boolean | Indica se a candidatura foi criada pelo robô. |
| `arquivada` | boolean | Indica se a candidatura está arquivada. |
| `notas` | string | Anotações relacionadas à candidatura. |

### Exemplo completo

```json
{
  "id": "c123",
  "empresa": "Empresa Exemplo",
  "cargo": "Desenvolvedor Backend Java",
  "plataforma": "LinkedIn",
  "etapa": "enviada",
  "aderencia": 7,
  "salario": null,
  "palavras": [],
  "historico": [
    {
      "etapa": "enviada",
      "em": 1797000000000
    }
  ],
  "enviadaEm": 1797000000000,
  "atualizadaEm": 1797000000000,
  "peloRobo": false,
  "arquivada": false,
  "notas": ""
}
```

O exemplo representa a estrutura de uma candidatura recém-criada. O identificador e os horários são ilustrativos.

## 6. CriarCandidatura

Representa os dados enviados pelo Frontend para criar uma candidatura.

| Campo | Tipo | Obrigatório |
|---|---|---|
| `empresa` | string | Sim |
| `cargo` | string | Sim |
| `plataforma` | Plataforma | Sim |

O Backend gera os demais campos da candidatura.

### Exemplo

```json
{
  "empresa": "Empresa Exemplo",
  "cargo": "Desenvolvedor Backend Java",
  "plataforma": "LinkedIn"
}
```

## 7. Estruturas de atualização

As atualizações são realizadas por operações específicas.

### Atualizar etapa

```json
{
  "etapa": "tecnica"
}
```

### Atualizar notas

```json
{
  "notas": "Entrevista inicial realizada."
}
```

### Atualizar arquivamento

```json
{
  "arquivada": true
}
```

O Backend atualiza `atualizadaEm` após cada alteração.

Quando a etapa é alterada, o Backend também registra a mudança no `historico`.

## 8. ListaCandidaturas

Representa a resposta da listagem paginada.

| Campo | Tipo | Descrição |
|---|---|---|
| `dados` | Candidatura[] | Lista de candidaturas encontradas. |
| `pagina` | integer | Número da página atual. |
| `limite` | integer | Quantidade máxima de registros por página. |
| `quantidade` | integer | Quantidade de registros retornados nesta página. |
| `total` | integer | Quantidade total de registros encontrados pelos filtros. |
| `totalPaginas` | integer | Quantidade total de páginas. |

Regras:

- Página padrão: `1`.
- Limite padrão: `20`.
- Limite máximo: `100`.
- Valores inválidos de paginação retornam `400 DADOS_INVALIDOS`.

### Exemplo

```json
{
  "dados": [],
  "pagina": 1,
  "limite": 20,
  "quantidade": 0,
  "total": 0,
  "totalPaginas": 0
}
```

## 9. Erro

Representa o formato padrão de erro da API.

| Campo | Tipo | Descrição |
|---|---|---|
| `erro.codigo` | string | Código identificador do erro. |
| `erro.mensagem` | string | Descrição do erro. |

### Exemplo

```json
{
  "erro": {
    "codigo": "CANDIDATURA_NAO_ENCONTRADA",
    "mensagem": "A candidatura solicitada não foi encontrada."
  }
}
```

Os códigos e respectivos status HTTP estão documentados em `erros.md`.

## 10. Propriedade da candidatura

O proprietário da candidatura é identificado pelo Backend por meio do token de autenticação.

O identificador do proprietário não faz parte dos 14 campos públicos de `Candidatura` nem deve ser enviado pelo Frontend.

O Backend deve garantir que cada usuário acesse somente suas próprias candidaturas.

## 11. Referências técnicas

- Frontend: `frontend/src/dominio/tipos.ts`.
- Contrato técnico: `openapi.yaml`.
- Descrição das operações: `endpoints.md`.
- Tratamento de erros: `erros.md`.
- Exemplos de comunicação: `exemplos.md`.

## 12. Status

**Proposta em elaboração.**

Os campos e estruturas documentados representam a proposta de contrato da Issue #4.

A aprovação formal depende da revisão de uma pessoa do Frontend e uma pessoa do Backend.