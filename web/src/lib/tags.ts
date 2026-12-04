import { useEffect, useState } from 'react'
import { api } from './api'
import type { Tag } from './types'

export function useTags(): Tag[] | null {
  const [tags, setTags] = useState<Tag[] | null>(null)
  useEffect(() => {
    api
      .get<{ tags: Tag[] }>('/_api/tags')
      .then((r) => setTags(r.tags))
      .catch(() => setTags([]))
  }, [])
  return tags
}
