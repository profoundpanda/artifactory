// Postview browser SDK, injected into every artifact page as /_pv/sdk.js.
// It exposes window.postview (live collections, the current viewer, people)
// and window.storage (compatible with the storage API Claude artifacts use).
;(() => {
  if (window.postview) return

  const base = '/_pv'

  async function request(path, body) {
    const init = body === undefined ? { credentials: 'same-origin' } : {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', 'X-Postview': '1' },
      body: JSON.stringify(body),
    }
    const res = await fetch(base + path, init)
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      const err = new Error(data.message || res.statusText)
      err.status = res.status
      throw err
    }
    return data
  }

  const newId = () =>
    (crypto.randomUUID ? crypto.randomUUID() : Date.now().toString(36) + Math.random().toString(36).slice(2)).replace(/[^A-Za-z0-9_-]/g, '')

  function mergePatch(target, patch) {
    const out = { ...target }
    for (const [k, v] of Object.entries(patch)) {
      if (v === null) delete out[k]
      else if (v && typeof v === 'object' && !Array.isArray(v)) out[k] = mergePatch(out[k] && typeof out[k] === 'object' ? out[k] : {}, v)
      else out[k] = v
    }
    return out
  }

  // sync keeps every subscribed collection up to date over one event stream.
  const sync = {
    collections: new Map(),
    source: null,
    cursor: 0,
    queue: [],
    flushing: false,

    get(name) {
      if (!this.collections.has(name)) this.collections.set(name, new Collection(name))
      return this.collections.get(name)
    },

    async load(col) {
      const snap = await request(`/data/snapshot?c=${encodeURIComponent(col.name)}`)
      col.reset(snap.collections[col.name] || [], snap.cursor)
      if (!this.source) {
        this.cursor = snap.cursor
        this.connect()
      }
    },

    connect() {
      this.source = new EventSource(`${base}/data/events?cursor=${this.cursor}`)
      this.source.addEventListener('change', (e) => {
        const ev = JSON.parse(e.data)
        this.cursor = Math.max(this.cursor, ev.seq)
        const col = this.collections.get(ev.collection)
        if (col) col.applyServer(ev)
      })
      this.source.addEventListener('cursor', (e) => {
        this.cursor = Math.max(this.cursor, Number(e.data))
      })
      this.source.addEventListener('reset', () => this.reloadAll())
    },

    reloadAll() {
      if (this.source) this.source.close()
      this.source = null
      for (const col of this.collections.values()) if (col.loaded) this.load(col)
    },

    send(op) {
      return new Promise((resolve, reject) => {
        this.queue.push({ op, resolve, reject })
        if (!this.flushing) {
          this.flushing = true
          queueMicrotask(() => this.flush())
        }
      })
    },

    async flush() {
      const batch = this.queue.splice(0, 100)
      try {
        const { results } = await request('/data/ops', { ops: batch.map((b) => b.op) })
        results.forEach((r, i) => {
          const { op, resolve, reject } = batch[i]
          const col = this.collections.get(op.collection)
          if (r.ok) {
            if (col) col.ack(op.clientOpId, r)
            resolve(r.doc)
          } else {
            if (col) col.rollback(op.clientOpId)
            reject(new Error(r.error))
          }
        })
      } catch (err) {
        for (const { op, reject } of batch) {
          const col = this.collections.get(op.collection)
          if (col) col.rollback(op.clientOpId)
          reject(err)
        }
      }
      if (this.queue.length) return this.flush()
      this.flushing = false
    },
  }

  // A Collection's visible state is the server's documents with this page's
  // unacknowledged writes applied on top, so changes appear instantly.
  class Collection {
    constructor(name) {
      this.name = name
      this.server = new Map()
      this.pending = []
      this.listeners = new Set()
      this.loaded = false
      this.cursor = 0
      this.ready = null
      this.snapshot = []
    }

    reset(docs, cursor) {
      this.server = new Map(docs.map((d) => [d._id, d]))
      this.cursor = cursor
      this.loaded = true
      this.emit()
    }

    applyServer(ev) {
      if (ev.seq <= this.cursor) return
      if (ev.doc) this.server.set(ev.id, ev.doc)
      else this.server.delete(ev.id)
      this.emit()
    }

    ack(clientOpId, result) {
      this.pending = this.pending.filter((p) => p.clientOpId !== clientOpId)
      if (result.doc) {
        const current = this.server.get(result.id)
        if (!current || current._version <= result.doc._version) this.server.set(result.id, result.doc)
      } else this.server.delete(result.id)
      this.emit()
    }

    rollback(clientOpId) {
      this.pending = this.pending.filter((p) => p.clientOpId !== clientOpId)
      this.emit()
    }

    view() {
      const docs = new Map(this.server)
      const now = new Date().toISOString()
      for (const p of this.pending) {
        const existing = docs.get(p.id)
        if (p.op === 'add') docs.set(p.id, { ...p.data, _id: p.id, _owner: viewerId, _created: now, _updated: now, _version: 0, _pending: true })
        else if (p.op === 'update' && existing) docs.set(p.id, { ...mergePatch(existing, p.data), _pending: true })
        else if (p.op === 'replace' && existing) docs.set(p.id, { ...p.data, _id: p.id, _owner: existing._owner, _created: existing._created, _pending: true })
        else if (p.op === 'remove') docs.delete(p.id)
      }
      return [...docs.values()].sort((a, b) => (a._created < b._created ? -1 : a._created > b._created ? 1 : a._id < b._id ? -1 : 1))
    }

    emit() {
      this.snapshot = this.view()
      for (const fn of this.listeners) fn(this.snapshot)
    }

    ensureLoaded() {
      if (!this.ready)
        this.ready = sync.load(this).catch((err) => {
          this.ready = null
          throw err
        })
      return this.ready
    }

    subscribe(fn) {
      this.listeners.add(fn)
      if (this.loaded) fn(this.snapshot)
      this.ensureLoaded().catch((err) => console.error(`postview: could not load "${this.name}":`, err.message))
      return () => this.listeners.delete(fn)
    }

    async list() {
      await this.ensureLoaded()
      return this.snapshot
    }

    async get(id) {
      await this.ensureLoaded()
      return this.snapshot.find((d) => d._id === id) || null
    }

    write(op, id, data) {
      const clientOpId = newId()
      this.pending.push({ clientOpId, op, id, data })
      this.emit()
      return sync.send({ clientOpId, collection: this.name, op, id, data })
    }

    add(data) {
      return this.write('add', newId(), data)
    }
    update(id, patch) {
      return this.write('update', id, patch)
    }
    replace(id, data) {
      return this.write('replace', id, data)
    }
    remove(id) {
      return this.write('remove', id)
    }
    async history(id) {
      return (await request(`/data/history?c=${encodeURIComponent(this.name)}&id=${encodeURIComponent(id)}`)).changes
    }
  }

  let viewerId = null
  let mePromise = null
  let peoplePromise = null

  window.postview = {
    version: 1,
    collection: (name) => sync.get(name),
    me() {
      if (!mePromise)
        mePromise = request('/me').then((r) => {
          viewerId = r.user ? r.user.id : null
          return r.user
        })
      return mePromise
    },
    people() {
      if (!peoplePromise) peoplePromise = request('/people').then((r) => r.people)
      return peoplePromise
    },
    signIn() {
      location.href = `${base}/login?to=${encodeURIComponent(location.pathname + location.search)}`
    },
  }
  window.postview.me().catch(() => {})

  if (!window.storage) {
    const kv = (body) => request('/data/kv', body)
    window.storage = {
      async get(key, shared = false) {
        const { item } = await kv({ op: 'get', key, shared })
        return item
      },
      async set(key, value, shared = false) {
        const { item } = await kv({ op: 'set', key, value: String(value), shared })
        return item
      },
      async delete(key, shared = false) {
        const { deleted } = await kv({ op: 'delete', key, shared })
        return { key, deleted, shared }
      },
      async list(prefix = '', shared = false) {
        const { keys } = await kv({ op: 'list', prefix, shared })
        return { keys, prefix, shared }
      },
    }
  }
})()
