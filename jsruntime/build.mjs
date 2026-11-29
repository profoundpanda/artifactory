// Bundles the libraries that React artifacts may import into browser-ready ES
// modules. One build with code splitting guarantees a single React instance.
import { build } from 'esbuild'
import { createRequire } from 'node:module'
import { copyFileSync, cpSync, mkdirSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const require = createRequire(import.meta.url)
const out = 'dist'
const entriesDir = '.entries'

// Specifier → output name. CommonJS packages get generated entries that re-export
// every named export, which `export *` can't do for CommonJS.
const commonjs = {
  react: 'react',
  'react-dom': 'react-dom',
  'react-dom/client': 'react-dom-client',
  'react/jsx-runtime': 'react-jsx-runtime',
  papaparse: 'papaparse',
  lodash: 'lodash',
}
const esm = {
  'lucide-react': 'lucide-react',
  recharts: 'recharts',
  d3: 'd3',
  'date-fns': 'date-fns',
}

rmSync(out, { recursive: true, force: true })
rmSync(entriesDir, { recursive: true, force: true })
mkdirSync(entriesDir)

const entryPoints = {}
for (const [spec, name] of Object.entries(commonjs)) {
  const names = Object.keys(require(spec)).filter((k) => k !== 'default' && /^[A-Za-z_$][\w$]*$/.test(k))
  const src = `import * as m from ${JSON.stringify(spec)};\nexport default (m.default ?? m);\nexport const { ${names.join(', ')} } = m;\n`
  const file = join(entriesDir, `${name}.js`)
  writeFileSync(file, src)
  entryPoints[name] = file
}
for (const [spec, name] of Object.entries(esm)) {
  const file = join(entriesDir, `${name}.js`)
  writeFileSync(file, `export * from ${JSON.stringify(spec)};\n`)
  entryPoints[name] = file
}

await build({
  entryPoints,
  outdir: out,
  bundle: true,
  splitting: true,
  format: 'esm',
  minify: true,
  target: 'es2020',
  chunkNames: 'chunks/[name]-[hash]',
  define: { 'process.env.NODE_ENV': '"production"' },
  legalComments: 'none',
  logLevel: 'warning',
})

copyFileSync(require.resolve('@tailwindcss/browser'), join(out, 'tailwind.js'))
mkdirSync(join(out, 'pdfjs'))
for (const f of ['pdf.min.mjs', 'pdf.worker.min.mjs']) copyFileSync(require.resolve(`pdfjs-dist/build/${f}`), join(out, 'pdfjs', f))
cpSync('viewers', join(out, 'viewers'), { recursive: true })

const imports = {}
for (const [spec, name] of Object.entries({ ...commonjs, ...esm })) imports[spec] = `/_pv/runtime/${name}.js`
writeFileSync(join(out, 'importmap.json'), JSON.stringify({ imports }, null, 2))
writeFileSync(join(out, '.gitkeep'), '')
rmSync(entriesDir, { recursive: true, force: true })
console.log('runtime built:', Object.keys(imports).join(', '))
