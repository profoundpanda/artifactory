# App data reference

Every artifact can keep live, shared data. The SDK is injected into every HTML page an artifact serves, so there's nothing to install.

## Collections

A collection is a list of JSON documents. Everyone viewing the artifact sees the same documents, and changes appear for everyone within a fraction of a second.

```js
const tasks = postview.collection('tasks')

const stop = tasks.subscribe((docs) => render(docs)) // called now and after every change
await tasks.add({ title: 'Draft launch post', done: false }) // resolves to the stored document
await tasks.update(id, { done: true }) // merges fields; null removes a field
await tasks.replace(id, { title: 'New title' }) // replaces all fields
await tasks.remove(id)
const docs = await tasks.list() // the current documents
const doc = await tasks.get(id)
const changes = await tasks.history(id) // [{ seq, op, patch, by, at }]
```

Every document has read-only fields:

| Field | Meaning |
|---|---|
| `_id` | Document id |
| `_owner` | User id of the person who created it |
| `_created` / `_updated` | Timestamps |
| `_version` | Increases with every change |
| `_pending` | Present while a change made on this page is being saved |

Documents arrive sorted oldest first. Writes show up on the page immediately and are rolled back if the server refuses them; the returned promise rejects with the reason.

## React

React artifacts can import the hooks from `postview`:

```jsx
import { useCollection, useMe, usePeople } from 'postview'

const [tasks, { add, update, replace, remove, history }] = useCollection('tasks')
const me = useMe() // undefined while loading, null when not signed in
const people = usePeople() // members who can be assigned or mentioned
```

## The viewer and people

```js
const me = await postview.me() // { id, name, email, avatarUrl, canWrite, canManage } or null
const people = await postview.people() // [{ id, name, email, avatarUrl }]; empty for anonymous visitors
postview.signIn() // send an anonymous visitor through sign-in and back
```

## Permissions

Each collection has four rules: `read`, `create`, `update` and `delete`. Each rule is set to one of these levels:

| Level | Who |
|---|---|
| `viewer` | Anyone who can open the artifact. Anonymous visitors on public artifacts can read, never write. |
| `member` | Signed-in members who can open the artifact |
| `own` | The document's creator, plus anyone who can publish the artifact |
| `editor` | People who can publish the artifact (its owner, admins, and members when access is internal write) |
| `owner` | The artifact's owner and admins |

The default for every collection is `read: viewer, create: member, update: own, delete: own`. To change it, add `postview.json` next to your files:

```json
{
  "collections": {
    "tasks": { "read": "viewer", "create": "member", "update": "member", "delete": "own" },
    "settings": { "create": "editor", "update": "editor", "delete": "editor" }
  }
}
```

In a single HTML file, use an inline block instead:

```html
<script type="application/postview+json">
  { "collections": { "tasks": { "update": "member" } } }
</script>
```

Collection names start with a letter and may contain letters, digits, `-` and `_` (up to 64 characters). Field names starting with `_` are reserved.

## Key-value storage

Code written for Claude's `window.storage` API works unchanged:

```js
await window.storage.set('votes', JSON.stringify(votes), true) // shared with everyone
const item = await window.storage.get('votes', true) // { key, value, shared } or null
await window.storage.set('theme', 'dark') // personal to the signed-in viewer
await window.storage.delete('theme')
const { keys } = await window.storage.list('poll:', true)
```

## Limits

Administrators can change these in Admin → Settings:

| Limit | Default |
|---|---|
| Data per artifact | 50 MB |
| Documents per collection | 10,000 |
| Document size | 256 KB |
| Writes per person per artifact | 20 per second |

The change log behind live updates keeps 90 days (and at least the last 10,000 changes). Current data is never trimmed.

## HTTP endpoints

The SDK uses these, all on the artifact's own origin:

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/_pv/data/snapshot?c=tasks,notes` | Current documents and a cursor |
| `GET` | `/_pv/data/events?cursor=N` | Server-sent events: `change` (`{seq, collection, id, doc}`, with `doc` null after a delete), `cursor`, `reset` |
| `POST` | `/_pv/data/ops` | `{ ops: [{ clientOpId, collection, op: add\|update\|replace\|remove, id, data, ifVersion }] }` |
| `GET` | `/_pv/data/history?c=tasks&id=…` | Change history of one document |
| `POST` | `/_pv/data/kv` | `{ op: get\|set\|delete\|list, key, value, prefix, shared }` |
| `GET` | `/_pv/me`, `/_pv/people` | The viewer, and people |

Writes must send `Content-Type: application/json` and `X-Postview: 1`. Cross-site forms can't send these headers, which protects against forged requests.
