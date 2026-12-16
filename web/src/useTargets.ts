import { useEffect, useState } from 'react'
import { parseTarget, parseTargets, type Target } from './api'

export type Connection = 'connecting' | 'live' | 'lost'

// Holds the target list and keeps it current from the SSE stream.
// EventSource reconnects by itself. Each reconnect starts with a snapshot,
// so the list repairs itself after a gap.
export function useTargets() {
  const [targets, setTargets] = useState<Map<string, Target>>(new Map())
  const [loaded, setLoaded] = useState(false)
  const [connection, setConnection] = useState<Connection>('connecting')

  useEffect(() => {
    const es = new EventSource('/api/events')
    es.onopen = () => setConnection('live')
    es.onerror = () => setConnection('lost')

    es.addEventListener('snapshot', (e) => {
      setTargets(new Map(parseTargets(e.data).map((t) => [t.id, t])))
      setLoaded(true)
    })
    es.addEventListener('result', (e) => {
      const t = parseTarget(JSON.parse(e.data))
      if (t) setTargets((m) => new Map(m).set(t.id, t))
    })
    es.addEventListener('removed', (e) => {
      const { id } = JSON.parse(e.data) as { id?: unknown }
      if (typeof id !== 'string') return
      setTargets((m) => {
        const next = new Map(m)
        next.delete(id)
        return next
      })
    })
    return () => es.close()
  }, [])

  return { targets: [...targets.values()], loaded, connection }
}
