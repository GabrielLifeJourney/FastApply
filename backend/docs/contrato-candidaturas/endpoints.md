# Endpoints — Contrato de Candidaturas

## 1. Objetivo

Documentar as rotas da API responsáveis pelas operações de candidaturas do FastApply.

Este documento complementa o `openapi.yaml`, que contém a especificação técnica principal.

As rotas descritas representam uma proposta de contrato, ainda sujeita à aprovação das equipes de Backend e Frontend.

## 2. Autenticação

Todas as rotas exigem uma sessão, criada no login pelo Discord (`GET /v1/auth/discord`).

A sessão vai num cookie `HttpOnly`. O navegador envia o cookie sozinho, e o Frontend não lê nem guarda nada:

```http
Cookie: __Host-fa_sessao={sessao}
```

Em desenvolvimento, sem HTTPS, o cookie se chama `fa_sessao`.

Nas requisições com corpo JSON, utilizar:

```http
Content-Type: application/json
```

O Backend identifica o proprietário das candidaturas pela sessão.

O Frontend não deve enviar `usuarioId` para determinar o proprietário de uma candidatura.

## 3. Listar candidaturas

**GET `/v1/candidaturas`**

Retorna as candidaturas pertencentes ao usuário autenticado.

### Parâmetros de consulta

| Parâmetro | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `busca` | string | Não | Pesquisa por empresa ou cargo. |
| `etapa` | string | Não | Filtra pela etapa da candidatura. |
| `plataforma` | string | Não | Filtra pela plataforma. |
| `incluirArquivadas` | boolean | Não | Inclui candidaturas arquivadas. Padrão: `false`. |
| `pagina` | integer | Não | Página solicitada. Padrão: `1`. |
| `limite` | integer | Não | Quantidade máxima por página. Padrão: `20`, máximo: `100`. |

Quando um filtro de etapa ou plataforma não for selecionado, o Frontend deve omitir o respectivo parâmetro.

Quando a opção de etapa for `todas`, o Frontend também deve omitir `etapa`.

A pesquisa por empresa ou cargo deve ignorar diferenças entre letras maiúsculas, minúsculas e acentuação.

### Regras

- Retornar somente candidaturas pertencentes ao usuário autenticado.
- Excluir candidaturas arquivadas por padrão.
- Incluir arquivadas quando `incluirArquivadas=true`.
- Aplicar os filtros antes da paginação.
- Não permitir `limite` superior a `100`.
- A página deve ser um número inteiro maior ou igual a `1`.
- O limite deve ser um número inteiro entre `1` e `100`.
- Valores inválidos de paginação retornam `400 DADOS_INVALIDOS`.

### Resposta

**HTTP 200 — OK**

Retorna uma lista paginada de candidaturas com os seguintes campos:

| Campo | Descrição |
|---|---|
| `dados` | Lista de candidaturas encontradas. |
| `pagina` | Número da página atual. |
| `limite` | Quantidade máxima solicitada por página. |
| `quantidade` | Quantidade de registros retornados nesta página. |
| `total` | Quantidade total de registros encontrados pelos filtros. |
| `totalPaginas` | Quantidade total de páginas. |

## 4. Criar candidatura

**POST `/v1/candidaturas`**

Cria uma nova candidatura para o usuário autenticado.

### Dados enviados pelo Frontend

```json
{
  "empresa": "Empresa Exemplo",
  "cargo": "Desenvolvedor Backend Java",
  "plataforma": "LinkedIn"
}
```

### Responsabilidades do Backend

O Backend deve:

- Validar os campos recebidos.
- Gerar o identificador da candidatura.
- Identificar o proprietário pela sessão.
- Definir a etapa inicial como `enviada`.
- Definir `aderencia` como `7`.
- Definir `salario` como `null`.
- Inicializar `palavras` como lista vazia.
- Inicializar `historico` com a etapa `enviada`.
- Gerar `enviadaEm` e `atualizadaEm`.
- Definir `peloRobo` como `false`.
- Definir `arquivada` como `false`.
- Inicializar `notas` como texto vazio.

O Frontend não deve enviar os campos gerados pelo Backend.

### Resposta

**HTTP 201 — Created**

Retorna a candidatura completa após a criação.

## 5. Consultar candidatura

**GET `/v1/candidaturas/{id}`**

Retorna os dados de uma candidatura específica.

### Parâmetro

| Parâmetro | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `id` | string | Sim | Identificador da candidatura. |

### Regras

- A candidatura deve pertencer ao usuário autenticado.
- Se não existir ou pertencer a outro usuário, retornar `404 CANDIDATURA_NAO_ENCONTRADA`.

### Resposta

**HTTP 200 — OK**

Retorna a candidatura completa.

## 6. Atualizar etapa

**PATCH `/v1/candidaturas/{id}/etapa`**

Altera a etapa de uma candidatura.

### Dados enviados pelo Frontend

```json
{
  "etapa": "tecnica"
}
```

### Regras

- Validar a nova etapa.
- Confirmar que a candidatura pertence ao usuário autenticado.
- Atualizar o campo `etapa`.
- Atualizar `atualizadaEm`.
- Adicionar um novo registro ao `historico`.
- Não apagar os registros anteriores do histórico.

### Resposta

**HTTP 200 — OK**

Retorna a candidatura atualizada.

### Erros possíveis

- `400 DADOS_INVALIDOS`
- `401 NAO_AUTENTICADO`
- `404 CANDIDATURA_NAO_ENCONTRADA`
- `409 CONFLITO`
- `422 VALIDACAO_FALHOU`
- `500 ERRO_INTERNO`

A condição específica que caracteriza um conflito deverá ser definida pelo Backend.

## 7. Atualizar notas

**PATCH `/v1/candidaturas/{id}/notas`**

Atualiza as notas de uma candidatura.

### Dados enviados pelo Frontend

```json
{
  "notas": "Conversa inicial realizada com o recrutador."
}
```

### Regras

- Validar o conteúdo recebido.
- Confirmar que a candidatura pertence ao usuário autenticado.
- Atualizar o campo `notas`.
- Atualizar `atualizadaEm`.

### Resposta

**HTTP 200 — OK**

Retorna a candidatura atualizada.

### Erros possíveis

- `400 DADOS_INVALIDOS`
- `401 NAO_AUTENTICADO`
- `404 CANDIDATURA_NAO_ENCONTRADA`
- `409 CONFLITO`
- `422 VALIDACAO_FALHOU`
- `500 ERRO_INTERNO`

A condição específica que caracteriza um conflito deverá ser definida pelo Backend.

## 8. Arquivar ou desarquivar candidatura

**PATCH `/v1/candidaturas/{id}/arquivamento`**

Altera o estado de arquivamento de uma candidatura.

### Dados enviados pelo Frontend

Para arquivar:

```json
{
  "arquivada": true
}
```

Para desarquivar:

```json
{
  "arquivada": false
}
```

### Regras

- Confirmar que a candidatura pertence ao usuário autenticado.
- Atualizar o campo `arquivada`.
- Atualizar `atualizadaEm`.
- Não excluir definitivamente a candidatura.

### Resposta

**HTTP 200 — OK**

Retorna a candidatura atualizada.

### Erros possíveis

- `400 DADOS_INVALIDOS`
- `401 NAO_AUTENTICADO`
- `404 CANDIDATURA_NAO_ENCONTRADA`
- `409 CONFLITO`
- `422 VALIDACAO_FALHOU`
- `500 ERRO_INTERNO`

A condição específica que caracteriza um conflito deverá ser definida pelo Backend.

## 9. Padrão de erros

Todas as respostas de erro devem seguir o mesmo formato:

```json
{
  "erro": {
    "codigo": "CODIGO_DO_ERRO",
    "mensagem": "Descrição do erro."
  }
}
```

| HTTP | Código | Quando utilizar |
|---|---|---|
| 400 | `DADOS_INVALIDOS` | Parâmetros ou estrutura da requisição inválidos. |
| 401 | `NAO_AUTENTICADO` | Sessão ausente, inválida, encerrada ou vencida. |
| 404 | `CANDIDATURA_NAO_ENCONTRADA` | Recurso inexistente ou sem acesso pelo usuário. |
| 409 | `CONFLITO` | Operação em conflito com o estado atual do recurso. |
| 422 | `VALIDACAO_FALHOU` | Dados recebidos não atendem às regras de validação. |
| 500 | `ERRO_INTERNO` | Erro inesperado no servidor. |

A distinção entre `400` e `422` é uma proposta:

- `400`: parâmetros ou estrutura da requisição inválidos.
- `422`: dados que não passam pelas regras de validação.

## 10. Regras de propriedade e segurança

- O usuário é identificado pela sessão.
- Nenhuma rota recebe `usuarioId` enviado pelo Frontend.
- O Backend verifica a propriedade antes de consultar ou alterar uma candidatura.
- Uma candidatura pertencente a outro usuário deve retornar `404 CANDIDATURA_NAO_ENCONTRADA`.
- Dados de um usuário não podem ser acessados por outro.

## 11. Limites do escopo

Este contrato contempla somente operações relacionadas a candidaturas.

Não fazem parte desta documentação:

- Cadastro e gerenciamento de vagas.
- Fila de tarefas do robô.
- Agenda.
- Análises e métricas.
- Implementação das rotas no Backend.

## 12. Referências

- `README.md`
- `openapi.yaml`
- `schemas.md`
- `erros.md`
- `exemplos.md`
- Issue #4 — Definir o contrato de candidaturas.

## 13. Status

**Proposta em elaboração.**

As definições deste documento representam a proposta de contrato da Issue #4.

A aprovação formal depende da revisão de uma pessoa do Frontend e uma pessoa do Backend.