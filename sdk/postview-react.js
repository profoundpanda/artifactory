// React bindings for the Postview SDK, imported by artifacts as 'postview'.
import { useEffect, useMemo, useState } from 'react'

const pv = () => window.postview

export function useCollection(name) {
  const collection = useMemo(() => pv().collection(name), [name])
  const [docs, setDocs] = useState(collection.snapshot)
  useEffect(() => collection.subscribe(setDocs), [collection])
  const actions = useMemo(
    () => ({
      add: (data) => collection.add(data),
      update: (id, patch) => collection.update(id, patch),
      replace: (id, data) => collection.replace(id, data),
      remove: (id) => collection.remove(id),
      history: (id) => collection.history(id),
      loaded: () => collection.loaded,
    }),
    [collection],
  )
  return [docs, actions]
}

export function useMe() {
  const [me, setMe] = useState(undefined)
  useEffect(() => {
    pv().me().then(setMe, () => setMe(null))
  }, [])
  return me
}

export function usePeople() {
  const [people, setPeople] = useState([])
  useEffect(() => {
    pv().people().then(setPeople, () => setPeople([]))
  }, [])
  return people
}

export const collection = (name) => pv().collection(name)
export const signIn = () => pv().signIn()
