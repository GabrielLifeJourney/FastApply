import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { domMax, LazyMotion } from 'motion/react'
import { Barra } from '@/componentes/Barra'

// Arquivo à parte da barra: o Motion lê a preferência de movimento uma vez só, e aqui o movimento está liberado.
beforeAll(() => {
  window.matchMedia = ((media: string) => ({ matches: false, media, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia
})

it('o ícone se mexe quando o mouse passa pelo item e volta ao desenho parado', async () => {
  render(
    <LazyMotion features={domMax} strict>
      <Barra rota="hoje" />
    </LazyMotion>,
  )
  const [lateral] = screen.getAllByRole('navigation', { name: 'Principal' })
  const agenda = within(lateral).getByRole('link', { name: /Agenda/ })
  const calendario = agenda.querySelector<SVGGElement>('mask g g')
  expect(calendario?.style.transform).not.toMatch(/rotate/)

  await userEvent.hover(agenda)
  await waitFor(() => expect(calendario?.style.transform).toMatch(/rotate/), { interval: 10 })
  await waitFor(() => expect(calendario?.style.transform).not.toMatch(/rotate/))
})
