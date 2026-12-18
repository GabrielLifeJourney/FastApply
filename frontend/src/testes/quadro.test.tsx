import { act, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { domMax, LazyMotion } from 'motion/react'
import Quadro from '@/componentes/Quadro'
import { type Candidatura, ETAPAS, type Etapa, NOME_ETAPA } from '@/dominio/tipos'
import { useLoja } from '@/estado/loja'

const inicial = useLoja.getState()
const LARGURA = 268
const DISTANCIA = 280
const ALTURA_CARTAO = 206

// jsdom não tem layout: põe as colunas lado a lado, cada uma com 800 px de altura.
function retangulo(this: Element): DOMRect {
  const coluna = this.closest('section')
  const indice = coluna ? ETAPAS.findIndex((e) => NOME_ETAPA[e] === coluna.getAttribute('aria-label')) : 0
  const ehCartao = this.getAttribute('aria-roledescription') !== null
  const x = indice * DISTANCIA
  const y = ehCartao ? 60 : 0
  const altura = ehCartao ? 196 : 800
  return { x, y, left: x, top: y, width: LARGURA, height: altura, right: x + LARGURA, bottom: y + altura, toJSON() {} } as DOMRect
}

const centroDa = (etapa: Etapa) => ({ clientX: ETAPAS.indexOf(etapa) * DISTANCIA + LARGURA / 2, clientY: 400 })
// O vão de 12 px entre Enviada e Triagem: o ponteiro não está em coluna nenhuma, mas o cartão ainda encosta nas duas.
const VAO = { clientX: LARGURA + (DISTANCIA - LARGURA) / 2, clientY: 400 }

const esperar = () => act(() => new Promise((r) => setTimeout(r, 0)))

function cartao(id: string, etapa: Etapa): Candidatura {
  return { ...inicial.candidaturas[0], id, etapa, empresa: `Empresa ${id}`, arquivada: false }
}

function QuadroDaLoja() {
  return <Quadro candidaturas={useLoja((s) => s.candidaturas)} />
}

function montar(candidaturas: Candidatura[]) {
  useLoja.setState({ candidaturas, aviso: null })
  render(
    <LazyMotion features={domMax}>
      <QuadroDaLoja />
    </LazyMotion>,
  )
}

const coluna = (etapa: Etapa) => screen.getByRole('region', { name: NOME_ETAPA[etapa] })
const contagem = (etapa: Etapa) => within(coluna(etapa)).getByRole('heading').textContent?.replace(NOME_ETAPA[etapa], '')
const rolagemDa = (etapa: Etapa) => within(coluna(etapa)).getByRole('list').parentElement as HTMLElement
const etapaDe = (id: string) => useLoja.getState().candidaturas.find((c) => c.id === id)?.etapa
const cartaoDe = (empresa: string) => screen.getByRole('button', { name: new RegExp(empresa) })

async function pegarComMouse(elemento: HTMLElement) {
  // Pega pela borda esquerda: no vão, o cartão fica quase todo sobre Triagem, e a coluna errada seria escolhida.
  const clientX = 10
  const clientY = 400
  fireEvent.mouseDown(elemento, { clientX, clientY })
  fireEvent.mouseMove(document, { clientX: clientX + 10, clientY })
  await esperar()
}

async function moverMouse(para: { clientX: number; clientY: number }) {
  fireEvent.mouseMove(document, para)
  await esperar()
}

async function soltarMouse(em: { clientX: number; clientY: number }) {
  await moverMouse(em)
  fireEvent.mouseUp(document, em)
  await esperar()
}

async function arrastarComTeclado(elemento: HTMLElement, fim: '[Space]' | '[Escape]') {
  const usuario = userEvent.setup()
  elemento.focus()
  await usuario.keyboard('[Space]')
  await esperar()
  for (let i = 0; i < 12; i++) {
    await usuario.keyboard('[ArrowRight]')
    await esperar()
  }
  await usuario.keyboard(fim)
  await esperar()
}

beforeAll(() => {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
  // matches: true também liga o movimento reduzido, então a queda não anima e o teste não espera animação.
  window.matchMedia = ((media: string) => ({ matches: true, media, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(retangulo)
  // A lista virtual lê o tamanho da rolagem por aqui; sem ele não mostra nenhum cartão.
  vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(800)
  vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(LARGURA)
})
afterEach(() => useLoja.setState(inicial, true))
afterAll(() => vi.restoreAllMocks())

describe('quadro', () => {
  it('move com o mouse: muda a etapa, as contagens e mostra o Desfazer', async () => {
    montar([cartao('a', 'enviada')])
    await pegarComMouse(cartaoDe('Empresa a'))
    await soltarMouse(centroDa('triagem'))
    expect(etapaDe('a')).toBe('triagem')
    expect(contagem('enviada')).toBe('0')
    expect(contagem('triagem')).toBe('1')
    expect(useLoja.getState().aviso?.desfazer).toBeDefined()
  })

  it('soltar no vão entre colunas não muda nada', async () => {
    montar([cartao('a', 'enviada')])
    await pegarComMouse(cartaoDe('Empresa a'))
    await soltarMouse(VAO)
    expect(etapaDe('a')).toBe('enviada')
    expect(useLoja.getState().aviso).toBeNull()
  })

  it('Esc cancela sem mudar a loja', async () => {
    montar([cartao('a', 'enviada')])
    await arrastarComTeclado(cartaoDe('Empresa a'), '[Escape]')
    expect(etapaDe('a')).toBe('enviada')
    expect(useLoja.getState().aviso).toBeNull()
    expect(document.body).toHaveTextContent(/Empresa a voltou para o lugar/)
  })

  it('muda de etapa pelo teclado e anuncia a nova em português', async () => {
    montar([cartao('a', 'enviada')])
    await arrastarComTeclado(cartaoDe('Empresa a'), '[Space]')
    expect(etapaDe('a')).toBe('triagem')
    expect(document.body).toHaveTextContent(/Empresa a solta em Triagem/)
  })

  it('numa coluna rolada com centenas de cartões, a rolagem não pula', async () => {
    const muitas = Array.from({ length: 300 }, (_, i) => cartao(`t${i}`, 'triagem'))
    montar([cartao('a', 'enviada'), ...muitas])
    const rolagem = rolagemDa('triagem')
    rolagem.scrollTop = 1000

    await pegarComMouse(cartaoDe('Empresa a'))
    await moverMouse(centroDa('triagem'))
    expect(rolagem.scrollTop).toBe(1000 + ALTURA_CARTAO)

    await moverMouse(VAO)
    expect(rolagem.scrollTop).toBe(1000)

    await soltarMouse(centroDa('triagem'))
    expect(etapaDe('a')).toBe('triagem')
    expect(contagem('triagem')).toBe('301')
    expect(rolagem.scrollTop).toBe(1000 + ALTURA_CARTAO)
  })
})
