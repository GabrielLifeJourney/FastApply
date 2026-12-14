# Exemplos — Contrato de Candidaturas

## 1. Objetivo

Apresentar exemplos de comunicação entre o Frontend e a API FastApply.

Os exemplos seguem as rotas, estruturas e regras definidas na proposta do contrato e no `openapi.yaml`.

Todos os dados utilizados são fictícios.

## 2. Listar candidaturas

**Requisição**

```http
GET /v1/candidaturas
Cookie: __Host-fa_sessao={sessao}
```

**Resposta — HTTP 200**

```json
{
  "dados": [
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
  ],
  "pagina": 1,
  "limite": 20,
  "quantidade": 1,
  "total": 1,
  "totalPaginas": 1
}
```

## 3. Listar com filtros

**Requisição**

```http
GET /v1/candidaturas?busca=Java&etapa=triagem&plataforma=LinkedIn&pagina=1&limite=20
Cookie: __Host-fa_sessao={sessao}
```

**Comportamento esperado**

A API retorna somente candidaturas do usuário autenticado que correspondam aos filtros enviados.

A pesquisa por empresa ou cargo ignora diferenças entre letras maiúsculas, minúsculas e acentuação.

Quando o Frontend seleciona a opção `todas` para etapa, deve omitir o parâmetro `etapa`.

## 4. Criar candidatura

**Requisição**

```http
POST /v1/candidaturas
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "empresa": "Empresa Exemplo",
  "cargo": "Desenvolvedor Backend Java",
  "plataforma": "LinkedIn"
}
```

**Resposta — HTTP 201**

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

O identificador, as datas e os valores iniciais são gerados pelo Backend.

## 5. Consultar candidatura

**Requisição**

```http
GET /v1/candidaturas/c123
Cookie: __Host-fa_sessao={sessao}
```

**Resposta — HTTP 200**

Retorna o objeto completo da candidatura correspondente, conforme o schema `Candidatura`.

## 6. Atualizar etapa

**Requisição**

```http
PATCH /v1/candidaturas/c123/etapa
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "etapa": "tecnica"
}
```

**Resposta — HTTP 200**

```json
{
  "id": "c123",
  "empresa": "Empresa Exemplo",
  "cargo": "Desenvolvedor Backend Java",
  "plataforma": "LinkedIn",
  "etapa": "tecnica",
  "aderencia": 7,
  "salario": null,
  "palavras": [],
  "historico": [
    {
      "etapa": "enviada",
      "em": 1797000000000
    },
    {
      "etapa": "tecnica",
      "em": 1797100000000
    }
  ],
  "enviadaEm": 1797000000000,
  "atualizadaEm": 1797100000000,
  "peloRobo": false,
  "arquivada": false,
  "notas": ""
}
```

O Backend registra a mudança no histórico e atualiza `atualizadaEm`.

## 7. Atualizar notas

**Requisição**

```http
PATCH /v1/candidaturas/c123/notas
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "notas": "Entrevista inicial realizada."
}
```

**Resposta — HTTP 200**

Retorna a candidatura completa com as novas notas e o campo `atualizadaEm` atualizado.

## 8. Arquivar candidatura

**Requisição**

```http
PATCH /v1/candidaturas/c123/arquivamento
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "arquivada": true
}
```

**Resposta — HTTP 200**

Retorna a candidatura completa com `arquivada: true`.

## 9. Desarquivar candidatura

**Requisição**

```http
PATCH /v1/candidaturas/c123/arquivamento
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "arquivada": false
}
```

**Resposta — HTTP 200**

Retorna a candidatura completa com `arquivada: false`.

## 10. Erro de dados inválidos

**Requisição**

```http
GET /v1/candidaturas?pagina=1&limite=150
Cookie: __Host-fa_sessao={sessao}
```

**Resposta — HTTP 400**

```json
{
  "erro": {
    "codigo": "DADOS_INVALIDOS",
    "mensagem": "Os parametros enviados sao invalidos."
  }
}
```

## 11. Erro de autenticação

**Requisição**

```http
GET /v1/candidaturas
```

**Resposta — HTTP 401**

```json
{
  "erro": {
    "codigo": "NAO_AUTENTICADO",
    "mensagem": "E necessario realizar a autenticacao."
  }
}
```

## 12. Erro de candidatura não encontrada

**Requisição**

```http
GET /v1/candidaturas/inexistente
Cookie: __Host-fa_sessao={sessao}
```

**Resposta — HTTP 404**

```json
{
  "erro": {
    "codigo": "CANDIDATURA_NAO_ENCONTRADA",
    "mensagem": "A candidatura solicitada nao foi encontrada."
  }
}
```

O mesmo resultado deve ser utilizado quando a candidatura pertence a outro usuário.

## 13. Erro de conflito

**Resposta — HTTP 409**

```json
{
  "erro": {
    "codigo": "CONFLITO",
    "mensagem": "A operacao nao pode ser concluida devido a um conflito."
  }
}
```

A condição específica que gera esse conflito ainda precisa ser definida pelo Backend.

## 14. Erro de validação

**Requisição**

```http
POST /v1/candidaturas
Cookie: __Host-fa_sessao={sessao}
Content-Type: application/json
```

**Corpo**

```json
{
  "empresa": "",
  "cargo": "",
  "plataforma": "LinkedIn"
}
```

**Resposta — HTTP 422**

```json
{
  "erro": {
    "codigo": "VALIDACAO_FALHOU",
    "mensagem": "Os dados enviados nao passaram pela validacao."
  }
}
```

## 15. Erro interno

**Resposta — HTTP 500**

```json
{
  "erro": {
    "codigo": "ERRO_INTERNO",
    "mensagem": "Ocorreu um erro interno no servidor."
  }
}
```

O Backend não deve expor informações internas, credenciais ou detalhes de infraestrutura.

## 16. Regras gerais dos exemplos

- O Frontend envia somente os campos necessários para cada operação.
- O Backend gera identificadores e datas.
- O proprietário é identificado pela sessão.
- O Backend retorna a candidatura completa após criação e atualização.
- Todas as respostas de erro seguem o padrão definido em `erros.md`.
- Os horários e identificadores apresentados são ilustrativos.
- Os exemplos representam o contrato proposto, não uma API já implementada.

## 17. Referências

- `README.md`
- `openapi.yaml`
- `endpoints.md`
- `schemas.md`
- `erros.md`
- Issue #4 — Definir o contrato de candidaturas.

## 18. Status

**Proposta em elaboração.**

Os exemplos representam o comportamento esperado do contrato e ainda dependem da aprovação formal das equipes de Frontend e Backend.