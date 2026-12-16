import { existsSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'

const PUBLICO = 'public'
const pagina = new DOMParser().parseFromString(readFileSync('index.html', 'utf8'), 'text/html')
const links = [...pagina.querySelectorAll('link[rel~="icon"], link[rel="apple-touch-icon"], link[rel="manifest"]')].map(
  (link) => link.getAttribute('href') ?? '',
)

describe('ícones do site', () => {
  it('o logo usa o azul e o amarelo da paleta', () => {
    const logo = readFileSync(join(PUBLICO, 'assets', 'logo.svg'), 'utf8')
    const paleta = readFileSync('src/index.css', 'utf8')
    for (const cor of ['marca-ciano', 'marca-amarelo']) expect(logo).toContain(`fill="${new RegExp(`--${cor}: (#\\w+)`).exec(paleta)?.[1]}"`)
  })

  it('a página aponta para arquivos que existem', () => {
    expect(links).toHaveLength(4)
    for (const href of links) expect(existsSync(join(PUBLICO, href)), href).toBe(true)
  })

  it('o manifesto tem os ícones no tamanho que promete', () => {
    const manifesto = join(PUBLICO, links.find((href) => href.endsWith('.webmanifest')) ?? '')
    const { icons } = JSON.parse(readFileSync(manifesto, 'utf8')) as { icons: { src: string; sizes: string }[] }
    expect(icons).toHaveLength(2)
    for (const { src, sizes } of icons) {
      const png = readFileSync(join(dirname(manifesto), src))
      expect(`${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`).toBe(sizes)
    }
  })
})
