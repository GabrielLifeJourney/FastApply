import { Animado } from '@/componentes/icones/Animado'
import { PlusIcon } from '@/componentes/icones/plus'
import { BotaoTema } from './BotaoTema'
import { useSessao } from '@/estado/sessao'
import { useTela } from '@/estado/tela'
import { Busca } from './Busca'
import { SpringButton } from './fluid/spring-button/SpringButton'

function Conta() {
  const conta = useSessao((s) => s.conta)
  const sair = useSessao((s) => s.sair)
  if (!conta) return null
  return (
    <div className="flex shrink-0 items-center gap-2 text-sm">
      {conta.foto_url && <img src={conta.foto_url} alt="" className="hidden size-8 rounded-full sm:block" />}
      <span className="hidden max-w-[160px] truncate font-medium xl:block">{conta.nome}</span>
      <button type="button" onClick={() => void sair()} className="min-h-11 rounded-full px-3 text-apagado transition-colors hover:bg-suave hover:text-tinta">
        Sair
      </button>
    </div>
  )
}

export function Topo() {
  const abrir = useTela((s) => s.abrir)
  return (
    <header className="relative z-20 flex items-center gap-3 px-4 py-3 lg:col-start-2 lg:px-8">
      <Busca />
      <span className="ml-auto hidden text-sm text-apagado md:block">Dados de exemplo</span>
      <Conta />
      <BotaoTema className="rounded-full bg-cartao lg:hidden" />
      <SpringButton onClick={(e) => abrir({ tipo: 'nova' }, e.currentTarget)} aria-label="Nova candidatura" className="flex shrink-0 items-center gap-2">
        <Animado icone={PlusIcon} className="size-[18px]" />
        <span className="hidden sm:inline">Nova candidatura</span>
      </SpringButton>
    </header>
  )
}
