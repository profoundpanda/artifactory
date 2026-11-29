import { useState } from 'react'
import { Check, Trash2 } from 'lucide-react'
import { useCollection, useMe, usePeople } from 'postview'

export default function TaskTracker() {
  const me = useMe()
  const people = usePeople()
  const [tasks, { add, update, remove }] = useCollection('tasks')
  const [title, setTitle] = useState('')
  const [assignee, setAssignee] = useState('')

  const nameOf = (id) => people.find((p) => p.id === id)?.name || 'Unassigned'
  const open = tasks.filter((t) => !t.done)
  const done = tasks.filter((t) => t.done)

  return (
    <div className="mx-auto max-w-2xl p-6">
      <h1 className="text-2xl font-semibold">Team tasks</h1>
      <p className="mb-6 text-sm text-gray-500">{me ? `Signed in as ${me.name || me.email}` : 'Sign in to add tasks'}</p>

      <form
        className="mb-6 flex flex-wrap gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (!title.trim()) return
          add({ title: title.trim(), assignee: assignee || null, done: false })
          setTitle('')
        }}
      >
        <input className="min-w-48 flex-1 rounded border px-3 py-2" placeholder="What needs doing?" value={title} onChange={(e) => setTitle(e.target.value)} />
        <select className="rounded border px-2 py-2" value={assignee} onChange={(e) => setAssignee(e.target.value)}>
          <option value="">Unassigned</option>
          {people.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name || p.email}
            </option>
          ))}
        </select>
        <button className="rounded bg-black px-4 py-2 text-white">Add</button>
      </form>

      {[['To do', open], ['Done', done]].map(([label, list]) => (
        <section key={label} className="mb-6">
          <h2 className="mb-2 text-sm font-medium uppercase tracking-wide text-gray-500">
            {label} · {list.length}
          </h2>
          <ul className="divide-y rounded border">
            {list.map((t) => (
              <li key={t._id} className="flex items-center gap-3 px-3 py-2">
                <button
                  aria-label={t.done ? 'Mark as not done' : 'Mark as done'}
                  className={`flex h-5 w-5 items-center justify-center rounded border ${t.done ? 'bg-green-600 text-white' : ''}`}
                  onClick={() => update(t._id, { done: !t.done })}
                >
                  {t.done && <Check size={14} />}
                </button>
                <span className={`flex-1 ${t.done ? 'text-gray-400 line-through' : ''}`}>{t.title}</span>
                <span className="text-xs text-gray-500">{nameOf(t.assignee)}</span>
                <button aria-label="Delete" className="text-gray-400 hover:text-red-600" onClick={() => remove(t._id)}>
                  <Trash2 size={16} />
                </button>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
