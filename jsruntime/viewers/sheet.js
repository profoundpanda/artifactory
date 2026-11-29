// Shows spreadsheet data (converted to JSON at publish time) as tabbed tables.
import { style, toolbar } from './common.js'

const root = document.getElementById('viewer')
const { src, title, download } = root.dataset

style(`
.pv-tabs{display:flex;gap:2px;overflow-x:auto;padding:0 14px;border-bottom:1px solid var(--line);background:var(--bg)}
.pv-tabs button{font:inherit;font-size:13px;padding:8px 12px;border:0;border-bottom:2px solid transparent;background:none;color:var(--muted);cursor:pointer;white-space:nowrap}
.pv-tabs button[aria-selected=true]{color:inherit;border-bottom-color:#0e7c6b}
.pv-grid{overflow:auto;max-height:calc(100vh - 92px)}
table{border-collapse:separate;border-spacing:0;font:13px/1.4 ui-sans-serif,system-ui,sans-serif;font-variant-numeric:tabular-nums}
th,td{border-right:1px solid var(--line);border-bottom:1px solid var(--line);padding:4px 8px;white-space:nowrap;max-width:360px;overflow:hidden;text-overflow:ellipsis}
thead th{position:sticky;top:0;background:var(--code);font-weight:500;color:var(--muted);z-index:1}
tbody th{position:sticky;left:0;background:var(--code);color:var(--muted);font-weight:400;text-align:right}
td.num{text-align:right}
.pv-note{padding:10px 14px;font-size:13px}
`)

const data = await (await fetch(src)).json()
toolbar(root, { title, download })
const tabs = document.createElement('nav')
tabs.className = 'pv-tabs'
root.append(tabs)
const grid = document.createElement('div')
grid.className = 'pv-grid'
root.append(grid)

const column = (i) => {
  let s = ''
  for (i++; i > 0; i = Math.floor((i - 1) / 26)) s = String.fromCharCode(65 + ((i - 1) % 26)) + s
  return s
}

function show(index) {
  const sheet = data.sheets[index]
  for (const [i, b] of [...tabs.children].entries()) b.setAttribute('aria-selected', String(i === index))
  const width = Math.max(0, ...sheet.rows.map((r) => r.length))
  const table = document.createElement('table')
  const head = table.createTHead().insertRow()
  head.append(document.createElement('th'))
  for (let c = 0; c < width; c++) {
    const th = document.createElement('th')
    th.textContent = column(c)
    head.append(th)
  }
  const body = table.createTBody()
  sheet.rows.forEach((row, r) => {
    const tr = body.insertRow()
    const th = document.createElement('th')
    th.textContent = String(r + 1)
    tr.append(th)
    for (let c = 0; c < width; c++) {
      const td = tr.insertCell()
      const v = row[c] ?? ''
      td.textContent = v
      td.title = v
      if (v !== '' && !isNaN(Number(v.replace(/[,%$€£]/g, '')))) td.className = 'num'
    }
  })
  grid.replaceChildren(table)
  if (sheet.truncated) {
    const note = document.createElement('p')
    note.className = 'pv-note pv-muted'
    note.textContent = 'Showing the first rows and columns only. Download the file to see everything.'
    grid.append(note)
  }
}

data.sheets.forEach((s, i) => {
  const b = document.createElement('button')
  b.textContent = s.name
  b.addEventListener('click', () => show(i))
  tabs.append(b)
})
if (data.sheets.length < 2) tabs.hidden = true
if (data.sheets.length) show(0)
