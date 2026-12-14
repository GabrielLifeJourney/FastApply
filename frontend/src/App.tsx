import { AnimatePresence, domMax, LazyMotion, MotionConfig } from 'motion/react'
import * as m from 'motion/react-m'
import { lazy, Suspense, useEffect, useRef } from 'react'
import { Avisos } from './componentes/Avisos'
import { Barra } from './componentes/Barra'
import { Modais } from './componentes/Modais'
import { Topo } from './componentes/Topo'
import { useAparencia } from './estado/aparencia'
import { useRobo } from './estado/robo'
import { type Rota, useRota } from './estado/rota'
import { useSessao } from './estado/sessao'
import { cn } from './lib/cn'
import Entrar from './telas/Entrar'

const TELAS: Record<Rota, ReturnType<typeof lazy>> = {
  hoje: lazy(() => import('./telas/Hoje')),
  candidaturas: lazy(() => import('./telas/Candidaturas')),
  fila: lazy(() => import('./telas/Fila')),
  agenda: lazy(() => import('./telas/Agenda')),
  analises: lazy(() => import('./telas/Analises')),
  mentor: lazy(() => import('./telas/Mentor')),
  integracoes: lazy(() => import('./telas/Integracoes')),
  perfil: lazy(() => import('./telas/Perfil')),
}

export function App() {
  const dentro = useSessao((s) => s.situacao === 'dentro')
  useEffect(() => {
    void useSessao.getState().carregar()
  }, [])
  return dentro ? <Portal /> : <Entrar />
}

function Portal() {
  const rota = useRota()
  const rolagem = useRef<HTMLElement>(null)
  const Tela = TELAS[rota]
  const recolhida = useAparencia((s) => s.recolhida)
  useRobo()
  useEffect(() => {
    rolagem.current?.scrollTo(0, 0)
  }, [rota])

  return (
    <LazyMotion features={domMax} strict>
      <MotionConfig reducedMotion="user" transition={{ type: 'spring', stiffness: 420, damping: 36 }}>
        <div
          className={cn(
            'grid h-full grid-rows-[auto_minmax(0,1fr)_auto] transition-[grid-template-columns] duration-300 ease-out motion-reduce:transition-none lg:grid-rows-[auto_minmax(0,1fr)]',
            recolhida ? 'lg:grid-cols-[77px_minmax(0,1fr)]' : 'lg:grid-cols-[232px_minmax(0,1fr)]',
          )}
        >
          <Barra rota={rota} />
          <Topo />
          <main ref={rolagem} className="relative min-w-0 overflow-x-hidden overflow-y-auto lg:col-start-2">
            <AnimatePresence mode="wait" initial={false}>
              <m.div
                key={rota}
                className="h-full"
                initial={{ opacity: 0, y: 14 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -8, transition: { duration: 0.12 } }}
              >
                <Suspense fallback={null}>
                  <Tela />
                </Suspense>
              </m.div>
            </AnimatePresence>
          </main>
        </div>
        <Modais />
        <Avisos />
      </MotionConfig>
    </LazyMotion>
  )
}
