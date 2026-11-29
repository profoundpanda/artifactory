// Renders a PDF either as a scrolling document or as a deck, one slide at a time.
import * as pdfjs from '../pdfjs/pdf.min.mjs'
import { button, style, toolbar } from './common.js'

pdfjs.GlobalWorkerOptions.workerSrc = new URL('../pdfjs/pdf.worker.min.mjs', import.meta.url).href

const root = document.getElementById('viewer')
const { src, title, download, mode } = root.dataset

style(`
#viewer{padding:16px;display:flex;flex-direction:column;align-items:center;gap:16px;background:var(--code);min-height:calc(100vh - 50px);box-sizing:border-box}
#viewer canvas{max-width:100%;height:auto!important;background:#fff;box-shadow:0 1px 4px rgba(0,0,0,.15)}
body.slides #viewer{padding:0;justify-content:center;min-height:calc(100vh - 50px);background:#111}
body.slides #viewer canvas{max-height:calc(100vh - 70px);width:auto!important;max-width:calc(100vw - 32px)}
body.slides:fullscreen .pv-bar{display:none}
body.slides:fullscreen #viewer{min-height:100vh}
body.slides:fullscreen #viewer canvas{max-height:100vh;max-width:100vw}
`)

const doc = await pdfjs.getDocument(src).promise

async function render(n, canvas) {
  const page = await doc.getPage(n)
  const scale = Math.min(3, Math.max(1.5, window.devicePixelRatio * 1.25))
  const viewport = page.getViewport({ scale })
  canvas.width = viewport.width
  canvas.height = viewport.height
  await page.render({ canvasContext: canvas.getContext('2d'), viewport }).promise
}

if (mode === 'slides') {
  document.body.classList.add('slides')
  let current = 1
  const counter = document.createElement('span')
  counter.className = 'pv-muted'
  const canvas = document.createElement('canvas')
  root.append(canvas)
  const show = async (n) => {
    current = Math.min(doc.numPages, Math.max(1, n))
    counter.textContent = `${current} / ${doc.numPages}`
    await render(current, canvas)
  }
  toolbar(root, {
    title,
    download,
    extra: [button('←', () => show(current - 1)), counter, button('→', () => show(current + 1)), button('Present', () => document.body.requestFullscreen?.())],
  })
  canvas.addEventListener('click', (e) => show(current + (e.offsetX < canvas.clientWidth / 3 ? -1 : 1)))
  window.addEventListener('keydown', (e) => {
    if (['ArrowRight', 'PageDown', ' ', 'Enter'].includes(e.key)) show(current + 1)
    if (['ArrowLeft', 'PageUp', 'Backspace'].includes(e.key)) show(current - 1)
    if (e.key === 'Home') show(1)
    if (e.key === 'End') show(doc.numPages)
    if (e.key === 'f') document.body.requestFullscreen?.()
  })
  show(Number(location.hash.slice(1)) || 1)
} else {
  const count = document.createElement('span')
  count.className = 'pv-muted'
  count.textContent = `${doc.numPages} page${doc.numPages === 1 ? '' : 's'}`
  toolbar(root, { title, download, extra: [count] })
  const observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (e.isIntersecting && !e.target.dataset.done) {
          e.target.dataset.done = '1'
          render(Number(e.target.dataset.page), e.target)
        }
      }
    },
    { rootMargin: '800px' },
  )
  for (let n = 1; n <= doc.numPages; n++) {
    const canvas = document.createElement('canvas')
    canvas.dataset.page = String(n)
    canvas.width = 816
    canvas.height = 1056
    root.append(canvas)
    observer.observe(canvas)
  }
}
