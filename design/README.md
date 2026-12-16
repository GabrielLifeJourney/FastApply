# Design do FastApply · proposta v2

> [!NOTE]
> Isto é uma **proposta** do squad Frontend. Vale como ponto de partida e precisa da aprovação do time antes de virar código.

Tudo o que aparece aqui segue a regra de negócio que já existe no portal (`frontend/src/dominio` e `frontend/src/estado`). Se o app não faz, a tela não mostra.

## O que ver primeiro

Não precisa instalar nada para revisar: as imagens estão em [`telas/`](telas).

| Imagem | O que mostra |
|---|---|
| [Capa](telas/proposta-0-capa.png) | Resumo e índice |
| [Design System](telas/proposta-design-system.png) | Cores (escuro e claro), tipografia, raio e espaço, marca e componentes |
| [Desktop escuro](telas/proposta-desktop-escuro.png) · [claro](telas/proposta-desktop-claro.png) | V01 a V10 e as telas de carregamento |
| [Mobile escuro](telas/proposta-mobile-escuro.png) · [claro](telas/proposta-mobile-claro.png) | M01 a M16 |
| [Modais escuro](telas/proposta-modais-escuro.png) · [claro](telas/proposta-modais-claro.png) | Diálogos, menus, avisos e estados (vazio, carregando, erro) |

Nomes das telas: **V** desktop, **M** mobile, **D** diálogo, **E** estado, **L** carregamento.

## O arquivo

[`fastapply.figcraft`](fastapply.figcraft) abre no FigCraft e tem duas páginas:

- **FastApply · Proposta**: capa, Design System e todas as telas, cada grupo em modo escuro e claro.
- **Arquivo · fora da regra e v1**: a versão anterior e o que saiu por não existir na regra de negócio (onboarding, confirmações extras e notificações).

Para as fontes aparecerem certas, use [`fonts/`](fonts): Outfit para títulos e números, Geist para o resto. As duas são livres (SIL Open Font License).

## Como o sistema funciona

- **Cores são variáveis**, separadas por papel: `superficie/*`, `texto/*`, `marca/*`, `status/*` e `etapa/*`. Cada uma tem um valor para o modo **Escuro** e outro para o **Claro**. As telas nunca usam cor solta, por isso o modo claro sai da mesma tela.
- **Raio e espaço também são variáveis**: `raio/cartao` 24, `raio/bloco` 18, `raio/controle` 14, `espaco/tela` 40, `espaco/cartao` 24 e `espaco/gap` 12.
- **Tipografia em estilos**: `Títulos/*` (Outfit) e `Texto/*` (Geist).
- **Componentes com variantes** no formato `Propriedade=valor`, por exemplo `Tipo=Primário, Tamanho=M`. As telas usam cópias ligadas ao componente: mudar o componente muda todas as telas.
- **Sem bordas e sem gradiente.** O que separa as coisas é o fundo e o espaço. Contraste AA nos textos.

As variáveis podem ser exportadas como CSS ou tema do Tailwind para o portal.

## Marca

- O **bumerangue** é a logo, em todo lugar: [`marca/boomerang.svg`](marca/boomerang.svg) e o ícone do app em [`marca/icone-app.svg`](marca/icone-app.svg).
- A **IA** (Mentor) é o personagem de dois olhos: [`marca/ia.svg`](marca/ia.svg) e [`marca/ia-esquerda.svg`](marca/ia-esquerda.svg). No portal, ele pisca e segue o cursor com os olhos.
- As animações (bumerangue girando, carregamento) estão desenhadas quadro a quadro na página de telas. No código, entram com uma biblioteca de animação a decidir.

## Como revisar

Comente no PR: o que falta, o que não faz sentido ou o que não segue a regra de negócio. Depois de aprovado, cada tela vira um card `[Frontend]` no [quadro](https://github.com/users/lucasmarujo/projects/3), seguindo o [padrão dos cards](../docs/cards.md).
