import MiniSearch from 'minisearch'
import { kindLabels } from '../components/KindIcon'
import type { Artifact } from './types'

// The dashboard already holds every artifact the person can see, so search runs in the browser.
export function buildIndex(artifacts: Artifact[]): MiniSearch<Artifact> {
  const index = new MiniSearch<Artifact>({
    fields: ['title', 'description', 'tags', 'owner', 'kind', 'slug'],
    extractField: (a, field) => {
      switch (field) {
        case 'tags':
          return a.tags.join(' ')
        case 'owner':
          return `${a.owner?.name ?? ''} ${a.owner?.email ?? ''}`
        case 'kind':
          return kindLabels[a.kind] ?? a.kind
        case 'slug':
          return a.slug.replace(/-/g, ' ')
        default:
          return String((a as unknown as Record<string, unknown>)[field] ?? '')
      }
    },
    searchOptions: {
      boost: { title: 3, tags: 2, description: 1.5 },
      prefix: true,
      fuzzy: (term) => (term.length > 3 ? 0.2 : false),
      combineWith: 'AND',
    },
  })
  index.addAll(artifacts)
  return index
}
