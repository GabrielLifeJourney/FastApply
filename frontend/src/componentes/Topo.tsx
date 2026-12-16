import { Animado } from '@/componentes/icones/Animado'
import { PlusIcon } from '@/componentes/icones/plus'
import type { Rota } from '@/estado/rota'
import { useTela } from '@/estado/tela'
import { Busca } from './Busca'
import { Marca } from './Marca'
import { MenuConta, usePessoa } from './MenuConta'
import { Avatar } from './ui/Avatar'
import { Botao } from './ui/Botao'

const NOME: Record<Rota, string> = {
  hoje: 'Hoje',
  candidaturas: 'Candidaturas',
  fila: 'Fila do robô',
  agenda: 'Agenda',
  analises: 'Análises',
  mentor: 'Mentor IA',
  integracoes: 'Integrações',
  perfil: 'Perfil',
}

/** Topo do painel: onde a pessoa está, a busca e a ação de nova candidatura. No mobile, a logo e a conta. */
export function Topo({ rota = 'hoje' }: { rota?: Rota }) {
  const abrir = useTela((s) => s.abrir)
  const pessoa = usePessoa()
  return (
    <header className="relative z-20 flex items-center gap-2.5 px-4 pt-4 pb-2 lg:px-8 lg:pt-5">
      <a href="#hoje" aria-label="FastApply, ir para Hoje" className="lg:hidden">
        <Marca />
      </a>
      <p className="hidden text-texto-apagado texto-detalhe lg:block">
        FastApply{' '}
        <span aria-hidden className="mx-2">
          ›
        </span>{' '}
        <span className="text-texto-suave">{NOME[rota]}</span>
      </p>
      <span className="ml-auto hidden text-texto-fraco texto-detalhe xl:block">Dados de exemplo</span>
      <div className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-2.5 xl:ml-4 xl:flex-none">
        <Busca />
        <Botao tamanho="m" onClick={(e) => abrir({ tipo: 'nova' }, e.currentTarget)} aria-label="Nova candidatura" className="max-sm:w-11 max-sm:px-0">
          <Animado icone={PlusIcon} className="size-[18px]" />
          <span className="hidden sm:inline">Nova candidatura</span>
        </Botao>
      </div>
      <MenuConta
        posicao="abaixo"
        className="lg:hidden"
        rotulo={`${pessoa.nome}, abrir menu da conta`}
        gatilho={() => <Avatar nome={pessoa.nome} foto={pessoa.foto} />}
      />
    </header>
  )
}
