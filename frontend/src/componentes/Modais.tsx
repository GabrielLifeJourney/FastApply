import { useTela } from '@/estado/tela'
import { DetalheCandidatura } from './DetalheCandidatura'
import { FormularioNova } from './FormularioNova'
import { Dialogo } from './ui/Dialogo'

export function Modais() {
  const { modal, aberto, fechar } = useTela()
  return (
    <Dialogo aberto={aberto && modal !== null} aoFechar={fechar} forma={modal?.tipo === 'candidatura' ? 'lateral' : 'central'} rotulo="titulo-modal">
      {modal?.tipo === 'candidatura' && <DetalheCandidatura key={modal.id} id={modal.id} />}
      {modal?.tipo === 'nova' && <FormularioNova />}
    </Dialogo>
  )
}
