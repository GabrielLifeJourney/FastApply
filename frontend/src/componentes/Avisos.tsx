import { AnimatePresence } from 'motion/react'
import * as m from 'motion/react-m'
import { useEffect, useRef } from 'react'
import { useLoja } from '@/estado/loja'
import { Aviso } from './ui/Aviso'

const DURACAO_DO_AVISO = 4500

/** O aviso de uma ação (D10): sobe embaixo, no centro, por cima até dos modais, e some sozinho. */
export function Avisos() {
  const aviso = useLoja((s) => s.aviso)
  const avisar = useLoja((s) => s.avisar)
  const camada = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!aviso) return
    const el = camada.current
    // Reabre a camada para ela ficar acima de um modal aberto depois dela.
    if (el?.matches(':popover-open')) el.hidePopover()
    el?.showPopover()
    const relogio = setTimeout(() => avisar(null), DURACAO_DO_AVISO)
    return () => clearTimeout(relogio)
  }, [aviso, avisar])

  const desfazer = aviso?.desfazer
  return (
    <div id="avisos" ref={camada} popover="manual">
      <AnimatePresence mode="popLayout">
        {aviso && (
          <m.div
            key={aviso.texto}
            initial={{ opacity: 0, y: 24, scale: 0.96 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 16, transition: { duration: 0.16 } }}
          >
            <Aviso
              texto={aviso.texto}
              acao={
                desfazer
                  ? {
                      nome: 'Desfazer',
                      aoClicar: () => {
                        desfazer()
                        avisar(null)
                      },
                    }
                  : undefined
              }
            />
          </m.div>
        )}
      </AnimatePresence>
    </div>
  )
}
