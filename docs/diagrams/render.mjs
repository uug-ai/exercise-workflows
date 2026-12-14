// Renders a diagram in the Learn designer format (docs/diagrams/*.json) to a
// self-contained SVG with Draw's own renderer, so the picture matches the
// architecture diagrams on learn.uug.ai and draw.uug.ai. It also prints the
// "Open in Draw" link for the README.
//
//   node docs/diagrams/render.mjs <path to a Draw checkout's web directory> docs/diagrams/workflow-flow.json
//
// Draw is https://github.com/uug-ai/collaborate; run `npm install` in its web
// directory first. The SVG is written next to the JSON under docs/images.
import { readFile, writeFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { pathToFileURL } from 'node:url'
import { basename, join, resolve } from 'node:path'

const [source, diagramPath] = process.argv.slice(2).map((arg) => resolve(arg))
if (!source || !diagramPath) throw new Error('Usage: node docs/diagrams/render.mjs <draw/web> <diagram.json>')
const require = createRequire(join(source, 'package.json'))
const load = (name) => import(pathToFileURL(require.resolve(name)).href)
const [{ createElement }, { renderToStaticMarkup }, { build }] = await Promise.all([load('react'), load('react-dom/server'), load('vite')])

const modules = {
  'templates/diagram.ts': ['diagramShapes'],
  'components/ConnectorView.tsx': ['Shapes'],
  'components/BlockView.tsx': ['BlockShadow'],
  'geometry.ts': ['bounds', 'union'],
}
const bundle = await build({
  configFile: false,
  root: source,
  logLevel: 'error',
  plugins: [{
    name: 'draw-renderer',
    resolveId(id) { if (id === 'draw-renderer' || id === join(source, 'draw-renderer')) return '\0draw-renderer' },
    load(id) {
      if (id === '\0draw-renderer') return Object.entries(modules)
        .map(([path, names]) => `export { ${names.join(', ')} } from ${JSON.stringify(join(source, 'src', path))};`).join('\n')
    },
  }],
  build: {
    write: false,
    minify: false,
    lib: { entry: 'draw-renderer', formats: ['es'] },
    rollupOptions: { external: ['react', 'react/jsx-runtime'], output: { paths: (id) => pathToFileURL(require.resolve(id)).href } },
  },
})
const outputs = Array.isArray(bundle) ? bundle.flatMap((result) => result.output) : bundle.output
const chunk = outputs.find((output) => output.type === 'chunk')
if (!chunk) throw new Error('Draw renderer bundle is missing')
const { diagramShapes, Shapes, BlockShadow, bounds, union } =
  await import(`data:text/javascript;base64,${Buffer.from(chunk.code).toString('base64')}`)

const css = await readFile(join(source, 'src/index.css'), 'utf8')
const palette = css.match(/:root \{[^}]+\}/)?.[0]
if (!palette) throw new Error('Missing Draw light palette')
const styles = ['block-card', 'block-title', 'block-subtitle', 'block-shadow'].map((name) => {
  const rule = css.match(new RegExp(`\\.${name} \\{[^}]+\\}`))?.[0]
  if (!rule) throw new Error(`Missing Draw block style: ${name}`)
  return rule
})

const json = await readFile(diagramPath, 'utf8')
const diagram = JSON.parse(json)
let index = 0
// Connections become Draw connectors; this is a flow, so every one gets an arrowhead.
const shapes = diagramShapes(diagram, () => `${basename(diagramPath, '.json')}-${index++}`)
  .map((shape) => (shape.kind === 'connector' ? { ...shape, head: true } : shape))
const box = union(shapes.map(bounds))
if (!box) throw new Error('The diagram is empty')
const area = { x: box.x - 24, y: box.y - 24, w: box.w + 48, h: box.h + 48 }
let svg = renderToStaticMarkup(createElement('svg', {
  xmlns: 'http://www.w3.org/2000/svg',
  viewBox: `${area.x} ${area.y} ${area.w} ${area.h}`,
  width: area.w,
  height: area.h,
  role: 'img',
},
createElement('title', null, diagram.title ?? basename(diagramPath, '.json')),
createElement('style', null, `${palette}\n${styles.join('\n')}`),
createElement('rect', { x: area.x, y: area.y, width: area.w, height: area.h, fill: 'var(--canvas)' }),
createElement('defs', null, createElement(BlockShadow)),
createElement(Shapes, { shapes })))
for (const href of new Set([...svg.matchAll(/<image[^>]+href="([^"]+)"/g)].map((match) => match[1]))) {
  if (!/^\/(?:badges|cloud|generic|kubernetes)\/[\w.-]+\.svg$/.test(href)) throw new Error(`Unexpected Draw asset: ${href}`)
  const asset = await readFile(join(source, 'public', href.slice(1)))
  svg = svg.replaceAll(`href="${href}"`, `href="data:image/svg+xml;base64,${asset.toString('base64')}"`)
}
const name = basename(diagramPath, '.json')
const out = resolve(diagramPath, '../../images', `${name}.svg`)
await writeFile(out, `<!-- Rendered from docs/diagrams/${name}.json by docs/diagrams/render.mjs with Draw's renderer (https://draw.uug.ai). Edit the JSON, not this file. -->\n${svg}\n`)
const { title: _title, ...link } = diagram
const encoded = Buffer.from(JSON.stringify(link)).toString('base64url')
console.log(`${out}: ${area.w}x${area.h}, ${shapes.length} shapes`)
console.log(`Open in Draw: https://draw.uug.ai/#diagram=${encoded}`)
