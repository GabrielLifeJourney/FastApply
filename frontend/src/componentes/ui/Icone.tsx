import { type Transition, useReducedMotion, type Variants } from 'motion/react'
import * as m from 'motion/react-m'
import { useId } from 'react'
import { cn } from '@/lib/cn'

/**
 * Traços dos ícones do Design System, num quadro de 20 por 20. A cor vem do texto (currentColor).
 * Cada ícone é dividido nas partes que se mexem: a animação "pulso" toca uma vez quando o item
 * da navegação recebe o mouse ou vira a tela atual (veja a Barra).
 */
const PARTES = {
  inicio: [
    'M0 8.333L10 0L20 8.333L20 18.889C20 19.503 19.503 20 18.889 20L13.333 20L13.333 13.333L6.667 13.333L6.667 20L1.111 20C0.497 20 0 19.503 0 18.889L0 8.333Z',
  ],
  candidaturas: ['M0 15L10 20L20 15', 'M0 10L10 15L20 10', 'M10 0L0 5L10 10L20 5L10 0Z'],
  fila: ['M2 4.5L15 4.5M2 10L15 10M2 15.5L9 15.5', 'M13 13L16 15.5L13 18'],
  agenda: ['M14.444 0L14.444 4.444M5.556 0L5.556 4.444M0 7.778L20 7.778M0 2.222L20 2.222L20 20L0 20L0 2.222Z'],
  analises: ['M0 0L0 20L20 20', 'M5.556 15.556L5.556 11.111', 'M11.111 15.556L11.111 6.667', 'M16.667 15.556L16.667 2.222'],
  integracoes: ['M10 20L10 15', 'M5 6L5 0M15 6L15 0M20 6L20 11C20 14.314 15.523 17 10 17C4.477 17 0 14.314 0 11L0 6L20 6Z'],
  perfil: [
    'M20 20L20 17.778C20 15.323 17.442 13.333 14.286 13.333L5.714 13.333C2.558 13.333 0 15.323 0 17.778L0 20',
    'M10 8.889C13.156 8.889 15.714 6.899 15.714 4.444C15.714 1.99 13.156 0 10 0C6.844 0 4.286 1.99 4.286 4.444C4.286 6.899 6.844 8.889 10 8.889Z',
  ],
} as const

export type NomeIcone = keyof typeof PARTES | 'mentor'

const TEMPO: Transition = { duration: 0.38, ease: 'easeInOut' }
const PARADO = { x: 0, y: 0, rotate: 0, scaleY: 1, pathLength: 1 }

/** Como cada parte se mexe no pulso. Toda animação começa e termina no desenho parado. */
function movimento(nome: NomeIcone, parte: number): Variants {
  const pulso = (alvo: Record<string, number[]>, atraso = 0): Variants => ({
    parado: PARADO,
    pulso: { ...alvo, transition: { ...TEMPO, delay: atraso } },
  })
  switch (nome) {
    case 'inicio':
      return pulso({ y: [0, -2.5, 0], scaleY: [1, 1.06, 1] })
    case 'candidaturas':
      return pulso({ y: [0, -2.5, 0] }, (2 - parte) * 0.06)
    case 'fila':
      return parte === 1 ? pulso({ x: [0, 2.5, 0] }) : pulso({})
    case 'agenda':
      return pulso({ rotate: [0, -10, 8, -4, 0] })
    case 'analises':
      return parte === 0 ? pulso({}) : pulso({ pathLength: [1, 0, 1] }, parte * 0.05)
    case 'integracoes':
      return parte === 1 ? pulso({ y: [0, 2.5, 0] }) : pulso({})
    case 'perfil':
      return parte === 1 ? pulso({ rotate: [0, -12, 10, 0] }) : pulso({})
    default:
      return pulso({})
  }
}

/** Onde cada parte gira ou estica, no quadro de 20 por 20. */
const ORIGEM: Partial<Record<NomeIcone, string>> = {
  inicio: '10px 20px',
  agenda: '10px 2px',
  perfil: '10px 9px',
  analises: '0 15.5px',
}

const PISCAR: Variants = {
  parado: { scaleY: 1 },
  pulso: { scaleY: [1, 0.1, 1, 0.1, 1], transition: { duration: 0.4, times: [0, 0.2, 0.45, 0.7, 1] } },
}

/** O balão da IA com dois olhos, cheio. Os olhos são vazados, então funciona em qualquer fundo. No pulso, pisca. */
function Mentor({ className, animar }: { className?: string; animar: boolean }) {
  const mascara = useId()
  const olho = animar ? { variants: PISCAR, style: { transformOrigin: '12px 8.9px', transformBox: 'view-box' as const } } : {}
  return (
    <svg viewBox="-1 -1 22 22" className={className} aria-hidden>
      <mask id={mascara}>
        <path
          fill="white"
          d="M0 11.15C0 5.627 4.477 1.15 10 1.15C15.523 1.15 20 5.627 20 11.15L20 13.316C20 17.01 17.003 20.007 13.309 20.007L1.429 20.007C0.64 20.007 0 19.367 0 18.579Z"
        />
        <m.rect x="9.4" y="6.43" width="2.2" height="5" rx="1.1" fill="black" {...olho} />
        <m.rect x="12.8" y="6.43" width="2.2" height="5" rx="1.1" fill="black" {...olho} />
      </mask>
      <rect x="-1" y="-1" width="22" height="22" fill="currentColor" mask={`url(#${mascara})`} />
    </svg>
  )
}

/**
 * Ícone do Design System, 20 por 20 e traço de 1,75. Decorativo: o nome do item aparece ao lado.
 * Dentro de um elemento do Motion que muda para o estado "pulso", ele anima; parado, é só o desenho.
 */
export function Icone({ nome, className }: { nome: NomeIcone; className?: string }) {
  const classe = cn('size-5 shrink-0', className)
  const animar = !useReducedMotion()
  if (nome === 'mentor') return <Mentor className={classe} animar={animar} />
  const arredondado = nome === 'fila'
  return (
    <svg
      viewBox="-1 -1 22 22"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.75}
      strokeLinecap={arredondado ? 'round' : undefined}
      strokeLinejoin={arredondado ? 'round' : undefined}
      className={classe}
      aria-hidden
    >
      {PARTES[nome].map((d, parte) => (
        <m.path
          key={d}
          d={d}
          variants={animar ? movimento(nome, parte) : undefined}
          style={{ transformOrigin: ORIGEM[nome] ?? '10px 10px', transformBox: 'view-box' }}
        />
      ))}
    </svg>
  )
}
