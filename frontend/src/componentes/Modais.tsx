import { lazy, Suspense } from 'react'
import { useTela } from '@/estado/tela'
import { FolhaPendencias } from './mobile/FolhaPendencias'
import { Dialogo } from './ui/Dialogo'

const DetalheCandidatura = lazy(() => import('./DetalheCandidatura').then(({ DetalheCandidatura }) => ({ default: DetalheCandidatura })))
const FormularioNova = lazy(() => import('./FormularioNova').then(({ FormularioNova }) => ({ default: FormularioNova })))

/** No mobile, o detalhe tem o fundo das telas, e a nova candidatura ocupa boa parte da altura (M07 e M11). */
const PAINEL = { candidatura: 'max-lg:bg-superficie-fundo', nova: 'max-lg:min-h-[58dvh]', pendencias: undefined } as const

export function Modais() {
  const { modal, aberto, origem, fechar } = useTela()
  return (
    <Dialogo
      aberto={aberto && modal !== null}
      aoFechar={fechar}
      forma={modal?.tipo === 'candidatura' ? 'lateral' : 'central'}
      rotulo="titulo-modal"
      origem={origem}
      className={modal ? PAINEL[modal.tipo] : undefined}
    >
      <Suspense
        fallback={
          <p id="titulo-modal" role="status" className="p-6">
            Carregando…
          </p>
        }
      >
        {modal?.tipo === 'candidatura' && <DetalheCandidatura key={modal.id} id={modal.id} />}
        {modal?.tipo === 'nova' && <FormularioNova />}
        {modal?.tipo === 'pendencias' && <FolhaPendencias />}
      </Suspense>
    </Dialogo>
  )
}
