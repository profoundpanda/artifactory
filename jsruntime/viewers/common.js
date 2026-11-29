// Shared chrome for document viewers: a slim toolbar with title and download.
export function toolbar(root, { title, download, extra = [] }) {
  const bar = document.createElement('header')
  bar.className = 'pv-bar'
  const name = document.createElement('span')
  name.className = 'pv-title'
  name.textContent = title
  bar.append(name, ...extra)
  if (download) {
    const a = document.createElement('a')
    a.href = download
    a.download = ''
    a.className = 'pv-button'
    a.textContent = 'Download'
    bar.append(a)
  }
  root.before(bar)
  return bar
}

export function button(label, onClick) {
  const b = document.createElement('button')
  b.className = 'pv-button'
  b.textContent = label
  b.addEventListener('click', onClick)
  return b
}

export const css = `
.pv-bar{position:sticky;top:0;z-index:2;display:flex;gap:10px;align-items:center;padding:8px 14px;background:var(--bg);border-bottom:1px solid var(--line);font-size:14px}
.pv-title{flex:1;min-width:0;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.pv-button{font:inherit;font-size:13px;padding:5px 10px;border:1px solid var(--line);border-radius:6px;background:transparent;color:inherit;text-decoration:none;cursor:pointer}
.pv-button:hover{background:var(--code)}
.pv-muted{color:var(--muted)}
`

export function style(text) {
  const s = document.createElement('style')
  s.textContent = css + text
  document.head.append(s)
}
