# Contrato de Candidaturas — FastApply

## 1. Objetivo

Definir o contrato de comunicação entre o Frontend e o Backend do FastApply para operações relacionadas a candidaturas.

O contrato permite que as duas equipes desenvolvam suas partes em paralelo, seguindo os mesmos campos, rotas, regras e formatos de resposta.

## 2. Escopo

### Incluído

- Listar candidaturas.
- Consultar uma candidatura específica.
- Criar candidatura.
- Atualizar candidatura.
- Filtrar por texto, etapa e plataforma.
- Paginar resultados.
- Padronizar respostas de erro.
- Definir autenticação e propriedade dos dados.
- Documentar requisições e respostas.

### Não incluído

- Vagas.
- Fila do robô.
- Agenda.
- Análises.
- Implementação do código da API.

## 3. Formato da API

- Estilo arquitetural: REST.
- Especificação: OpenAPI 3.1.
- Formato de dados: JSON.
- Prefixo das rotas: `/v1`.

## 4. Responsabilidades

### Frontend

- Enviar os dados necessários para cada operação.
- Fazer os pedidos pelo mesmo endereço do portal, para o navegador enviar o cookie da sessão.
- Apresentar os dados e erros retornados pela API.
- Não definir o identificador do proprietário da candidatura.

### Backend

- Validar os dados recebidos.
- Identificar o usuário autenticado.
- Garantir que cada usuário acesse somente suas próprias candidaturas.
- Gerar identificadores e datas.
- Controlar o histórico das etapas.
- Retornar respostas padronizadas.

## 5. Regras gerais

- Nenhum endpoint aceita o identificador do proprietário enviado pelo Frontend.
- O proprietário é identificado pela sessão.
- Candidaturas de outros usuários não podem ser consultadas ou alteradas.
- O acesso a uma candidatura de outro proprietário retorna `404 CANDIDATURA_NAO_ENCONTRADA`.
- Arquivar uma candidatura não significa excluí-la definitivamente.
- A etapa inicial de uma candidatura é `enviada`.
- Alterações de etapa devem atualizar o histórico.
- Todas as alterações devem atualizar `atualizadaEm`.

## 6. Criação de candidatura

O Frontend envia somente:

- `empresa`
- `cargo`
- `plataforma`

O Backend gera o identificador, as datas, o histórico e os valores iniciais dos demais campos.

Após a criação, o Backend retorna a candidatura completa.

## 7. Paginação

Parâmetros:

- `pagina`: padrão `1`.
- `limite`: padrão `20`.
- Limite máximo: `100`.

Solicitações com limite superior a `100` ou página inválida retornam `400 DADOS_INVALIDOS`.

## 8. Tratamento de erros

Todas as respostas de erro seguem o formato:

```json
{
  "erro": {
    "codigo": "CODIGO_DO_ERRO",
    "mensagem": "Descrição do erro."
  }
}
```

Códigos previstos:

| HTTP | Código |
|---|---|
| 400 | `DADOS_INVALIDOS` |
| 401 | `NAO_AUTENTICADO` |
| 404 | `CANDIDATURA_NAO_ENCONTRADA` |
| 409 | `CONFLITO` |
| 422 | `VALIDACAO_FALHOU` |
| 500 | `ERRO_INTERNO` |

## 9. Documentos relacionados

- `openapi.yaml`: especificação técnica da API.
- `endpoints.md`: descrição das rotas.
- `schemas.md`: definição dos campos e estruturas.
- `erros.md`: catálogo de erros e respostas.
- `exemplos.md`: exemplos de requisições e respostas.

## 10. Status

**Proposta em elaboração.**

As decisões registradas neste documento foram aprovadas como proposta pelo responsável por esta documentação.

A aprovação formal do contrato depende da revisão de uma pessoa do Frontend e uma pessoa do Backend.

A implementação da API não faz parte desta tarefa.
