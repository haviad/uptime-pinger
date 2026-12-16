import { useEffect, useState } from 'react'
import { removeTarget, type Status, type Target } from './api'

// A full latency bar means this many milliseconds or more.
export const BAR_FULL_MS = 2000

const rank: Record<Status, number> = { down: 0, pending: 1, up: 2 }
const TAG: Record<Status, string> = { down: 'tag-bad', pending: '', up: 'tag-ok' }

export const sortTargets = (ts: Target[]) =>
  [...ts].sort((a, b) => rank[a.status] - rank[b.status] || a.url.localeCompare(b.url))

function ago(iso: string, now: number): string {
  const s = Math.max(0, Math.round((now - Date.parse(iso)) / 1000))
  if (s < 5) return 'just now'
  if (s < 60) return `${s} s ago`
  if (s < 3600) return `${Math.floor(s / 60)} min ago`
  return `${Math.floor(s / 3600)} h ago`
}

function useNow(): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(id)
  }, [])
  return now
}

export function Table({ targets }: { targets: Target[] }) {
  const now = useNow()
  const [removeError, setRemoveError] = useState('')

  const remove = async (t: Target) => {
    setRemoveError('')
    try {
      await removeTarget(t.id)
    } catch (err) {
      setRemoveError(err instanceof Error ? err.message : 'Could not remove the URL.')
    }
  }

  return (
    <>
      {removeError && (
        <p className="form-error" role="alert">
          {removeError}
        </p>
      )}
      <div className="table-wrap frame">
        <table>
          <caption className="sr-only">Monitored URLs. Down URLs are listed first.</caption>
          <thead>
            <tr>
              <th scope="col">URL</th>
              <th scope="col">Status</th>
              <th scope="col">Code</th>
              <th scope="col" className="col-latency" title={`The bar is full at ${BAR_FULL_MS / 1000} s or more`}>
                Latency
                {/* Tick labels share the left edge and width of the tracks below. */}
                <span className="axis" aria-hidden="true">
                  <span>0</span>
                  <span>{BAR_FULL_MS / 2000} s</span>
                  <span>{BAR_FULL_MS / 1000} s+</span>
                </span>
              </th>
              <th scope="col">Checked</th>
              <th scope="col">
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {sortTargets(targets).map((t) => (
              <Row key={t.id} t={t} now={now} onRemove={remove} />
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}

function Row({ t, now, onRemove }: { t: Target; now: number; onRemove: (t: Target) => void }) {
  const checked = t.checkedAt !== null
  const pct = Math.min(100, Math.round((t.latencyMs / BAR_FULL_MS) * 100))
  return (
    <tr className={`row-${t.status}`}>
      <td className="cell-url" data-label="URL">
        <span className="url">{t.url}</span>
      </td>
      <td data-label="Status">
        {/* The key restarts the short highlight each time a result arrives. */}
        <span key={t.checks} className={`tag ${TAG[t.status]}${t.checks > 0 ? ' flash' : ''}`}>
          {t.status === 'pending' ? 'Pending' : t.status === 'up' ? 'Up' : 'Down'}
        </span>
        {t.status === 'down' && t.error && <span className="reason">{t.error}</span>}
      </td>
      <td className="num" data-label="Code">
        {t.code > 0 ? t.code : '–'}
      </td>
      <td data-label="Latency">
        {checked && t.code > 0 ? (
          <span className="latency">
            <span className="bar" aria-hidden="true">
              <span style={{ width: `${pct}%` }} />
            </span>
            <span className="num">{t.latencyMs} ms</span>
          </span>
        ) : (
          '–'
        )}
      </td>
      <td data-label="Checked">
        {t.checkedAt ? <time dateTime={t.checkedAt}>{ago(t.checkedAt, now)}</time> : 'Not yet'}
      </td>
      <td className="cell-action">
        <button type="button" className="btn btn-quiet" onClick={() => onRemove(t)} aria-label={`Remove ${t.url}`}>
          Remove
        </button>
      </td>
    </tr>
  )
}
