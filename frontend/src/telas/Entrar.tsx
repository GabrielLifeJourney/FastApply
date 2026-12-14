import { useEffect, useState } from 'react'
import { BotaoTema } from '@/componentes/BotaoTema'
import { SpringButton } from '@/componentes/fluid/spring-button/SpringButton'
import { ENDERECO_DE_ENTRADA, useSessao } from '@/estado/sessao'

const MOTIVOS = new Map([
  ['pedido_invalido', 'O pedido de entrada venceu. Tente de novo.'],
  ['cancelado', 'Você cancelou a entrada no Discord.'],
  ['codigo_recusado', 'O Discord recusou a entrada. Tente de novo.'],
  ['fora_da_comunidade', 'Só entra quem é membro do servidor da Acelera Dev no Discord.'],
  ['regras_pendentes', 'Aceite as regras do servidor no Discord e tente de novo.'],
  ['discord_indisponivel', 'O Discord não respondeu. Tente de novo em instantes.'],
])
const MOTIVO_GENERICO = 'Algo deu errado. Tente de novo em instantes.'

const lerMotivo = () => {
  const codigo = new URLSearchParams(location.search).get('erro_login')
  return codigo === null ? null : (MOTIVOS.get(codigo) ?? MOTIVO_GENERICO)
}

export default function Entrar() {
  const situacao = useSessao((s) => s.situacao)
  const carregar = useSessao((s) => s.carregar)
  const [motivo] = useState(lerMotivo)
  useEffect(() => {
    if (motivo) history.replaceState(null, '', location.pathname + location.hash)
  }, [motivo])

  return (
    <main className="grid h-full place-items-center overflow-y-auto px-4 py-10">
      <BotaoTema className="absolute top-4 right-4 rounded-full bg-cartao" />
      {situacao === 'carregando' ? (
        <p role="status" className="text-apagado">
          Carregando...
        </p>
      ) : (
        <section className="cartao grid w-full max-w-[420px] justify-items-center gap-4 p-8 text-center">
          <h1 className="text-[32px] leading-tight font-bold">FastApply</h1>
          {situacao === 'erro' ? (
            <>
              <p role="alert">Não deu para falar com o servidor.</p>
              <SpringButton onClick={() => void carregar()}>Tentar de novo</SpringButton>
            </>
          ) : (
            <>
              <p className="text-apagado">Entre com a sua conta do Discord para continuar.</p>
              {motivo && (
                <p role="alert" className="rounded-2xl bg-suave p-3">
                  {motivo}
                </p>
              )}
              <a href={ENDERECO_DE_ENTRADA} className="flex min-h-11 w-full items-center justify-center rounded-full bg-sol font-semibold text-noite">
                Entrar com o Discord
              </a>
            </>
          )}
        </section>
      )}
    </main>
  )
}
