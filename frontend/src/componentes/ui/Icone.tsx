import { type Transition, useReducedMotion, type Variants } from 'motion/react'
import * as m from 'motion/react-m'
import { type ReactNode, useId } from 'react'
import { cn } from '@/lib/cn'

/**
 * Ícones do Design System, na mesma linguagem do Mentor: formas cheias, cantos arredondados e detalhes
 * vazados, desenhados em proporção (nada esticado para caber no quadro). A cor vem do texto (currentColor).
 * Cada ícone é uma máscara: o que é branco aparece, o que é preto vaza. As partes que se mexem são grupos,
 * e a animação "pulso" toca uma vez quando o item da navegação recebe o mouse ou vira a tela atual (veja a Barra).
 * A animação só move ou gira as partes, nunca deforma o desenho.
 */

const TEMPO: Transition = { duration: 0.4, ease: 'easeInOut' }

type Alvo = Record<string, number[]>

function pulso(alvo: Alvo, atraso = 0): Variants {
  const parado = Object.fromEntries(Object.entries(alvo).map(([chave, valores]) => [chave, valores[0]]))
  return { parado, pulso: { ...alvo, transition: { ...TEMPO, delay: atraso } } }
}

/** Uma parte do ícone: um grupo que anima junto. A origem fica no quadro do ícone, salvo quando dita. */
type Parte = { variantes?: Variants; origem?: string; daPropriaForma?: boolean; desenho: ReactNode }

const vazado = { fill: 'black', stroke: 'none' } as const

const DESENHOS: Record<Exclude<NomeIcone, 'mentor'>, Parte[]> = {
  // Uma casinha com a porta aberta. Pula.
  inicio: [
    {
      variantes: pulso({ y: [0, -2.5, 0] }),
      desenho: (
        <>
          <path d="M2.5 8.9L10 2.6L17.5 8.9V17.6H2.5Z" />
          <rect x="8.2" y="11.6" width="3.6" height="8" rx="1.8" {...vazado} />
        </>
      ),
    },
  ],
  // Dois cartões do quadro, um na frente do outro. O de trás espia por cima e o da frente dá um passo.
  candidaturas: [
    {
      variantes: pulso({ x: [0, 1.5, 0], y: [0, -1.5, 0] }),
      desenho: <rect x="7" y="1.6" width="11" height="10.4" rx="2.8" />,
    },
    {
      variantes: pulso({ x: [0, -1, 0], y: [0, 1, 0] }, 0.05),
      desenho: (
        <>
          <rect x="2" y="7.6" width="11" height="10.4" rx="2.8" fill="black" stroke="black" strokeWidth={4} />
          <rect x="2" y="7.6" width="11" height="10.4" rx="2.8" />
          <rect x="4.6" y="11" width="4.4" height="1.7" rx="0.85" {...vazado} />
          <rect x="4.6" y="13.9" width="6" height="1.7" rx="0.85" {...vazado} />
        </>
      ),
    },
  ],
  // Tarefas em fila e o play do robô. A fila anda e o play empurra.
  fila: [
    { variantes: pulso({ x: [0, 1.5, 0] }), desenho: <rect x="2" y="2.6" width="16" height="3.4" rx="1.7" /> },
    { variantes: pulso({ x: [0, 1.5, 0] }, 0.05), desenho: <rect x="2" y="8.3" width="11.4" height="3.4" rx="1.7" /> },
    { variantes: pulso({ x: [0, 1.5, 0] }, 0.1), desenho: <rect x="2" y="14" width="7" height="3.4" rx="1.7" /> },
    { variantes: pulso({ x: [0, 2.5, 0] }, 0.1), desenho: <path d="M13 12.6L18 15.7L13 18.8Z" /> },
  ],
  // Calendário com as argolas e o dia marcado. Balança preso pelas argolas.
  agenda: [
    {
      variantes: pulso({ rotate: [0, -9, 7, -3, 0] }),
      origem: '10px 2px',
      desenho: (
        <>
          <rect x="2.2" y="4" width="15.6" height="14.2" rx="3.4" />
          <rect x="5.6" y="1.4" width="2.2" height="5" rx="1.1" />
          <rect x="12.2" y="1.4" width="2.2" height="5" rx="1.1" />
          <rect x="2" y="8.4" width="16" height="1.4" {...vazado} />
          <circle cx="13.3" cy="13.6" r="1.9" {...vazado} />
        </>
      ),
    },
  ],
  // Três barras que crescem. No pulso, cada uma desce e volta a subir.
  analises: [
    { variantes: pulso({ y: [0, 3, 0] }), desenho: <rect x="2" y="11" width="4.4" height="7.4" rx="2.2" /> },
    { variantes: pulso({ y: [0, 4, 0] }, 0.06), desenho: <rect x="7.8" y="6.4" width="4.4" height="12" rx="2.2" /> },
    { variantes: pulso({ y: [0, 5, 0] }, 0.12), desenho: <rect x="13.6" y="1.6" width="4.4" height="16.8" rx="2.2" /> },
  ],
  // Um plugue com a luz acesa. Os pinos encaixam para cima.
  integracoes: [
    { desenho: <rect x="9" y="14" width="2" height="5" rx="1" /> },
    {
      variantes: pulso({ y: [0, -2.5, 0] }),
      desenho: (
        <>
          <rect x="5.8" y="1.2" width="2.2" height="6" rx="1.1" />
          <rect x="12" y="1.2" width="2.2" height="6" rx="1.1" />
          <path d="M3.2 6.2H16.8V9.4C16.8 12.8 13.9 15.2 10 15.2C6.1 15.2 3.2 12.8 3.2 9.4Z" />
          <circle cx="10" cy="10.2" r="1.5" {...vazado} />
        </>
      ),
    },
  ],
  // Uma pessoa. A cabeça acena.
  perfil: [
    { desenho: <path d="M2.6 18.2C2.6 14.3 5.9 12 10 12C14.1 12 17.4 14.3 17.4 18.2Z" /> },
    {
      variantes: pulso({ rotate: [0, -14, 10, 0] }),
      origem: '10px 10.5px',
      desenho: <circle cx="10" cy="6.3" r="4.2" />,
    },
  ],
}

export type NomeIcone = 'inicio' | 'candidaturas' | 'fila' | 'agenda' | 'analises' | 'integracoes' | 'perfil' | 'mentor'

const PISCAR: Variants = {
  parado: { scaleY: 1 },
  pulso: { scaleY: [1, 0.1, 1, 0.1, 1], transition: { duration: 0.4, times: [0, 0.2, 0.45, 0.7, 1] } },
}

/** O balão da IA com dois olhos, cheio. Os olhos são vazados, então funciona em qualquer fundo. No pulso, pisca. */
function Mentor({ animar }: { animar: boolean }) {
  const olho = animar ? { variants: PISCAR, style: { transformOrigin: '12px 8.9px', transformBox: 'view-box' as const } } : {}
  return (
    <>
      <path
        fill="white"
        d="M0 11.15C0 5.627 4.477 1.15 10 1.15C15.523 1.15 20 5.627 20 11.15L20 13.316C20 17.01 17.003 20.007 13.309 20.007L1.429 20.007C0.64 20.007 0 19.367 0 18.579Z"
      />
      <m.rect x="9.4" y="6.43" width="2.2" height="5" rx="1.1" fill="black" {...olho} />
      <m.rect x="12.8" y="6.43" width="2.2" height="5" rx="1.1" fill="black" {...olho} />
    </>
  )
}

/**
 * Ícone do Design System, 20 por 20. Decorativo: o nome do item aparece ao lado.
 * Dentro de um elemento do Motion que muda para o estado "pulso", ele anima; parado, é só o desenho.
 */
export function Icone({ nome, className }: { nome: NomeIcone; className?: string }) {
  const mascara = useId()
  const animar = !useReducedMotion()
  return (
    <svg viewBox="-1 -1 22 22" className={cn('size-5 shrink-0', className)} aria-hidden>
      <mask id={mascara}>
        {nome === 'mentor' ? (
          <Mentor animar={animar} />
        ) : (
          <g fill="white" stroke="white" strokeWidth={1.2} strokeLinejoin="round">
            {DESENHOS[nome].map((parte, indice) => (
              <m.g
                // As partes de um ícone nunca mudam de ordem.
                // biome-ignore lint/suspicious/noArrayIndexKey: lista fixa
                key={indice}
                variants={animar ? parte.variantes : undefined}
                style={{ transformOrigin: parte.origem ?? '10px 10px', transformBox: 'view-box' }}
              >
                {parte.desenho}
              </m.g>
            ))}
          </g>
        )}
      </mask>
      <rect x="-1" y="-1" width="22" height="22" fill="currentColor" mask={`url(#${mascara})`} />
    </svg>
  )
}
