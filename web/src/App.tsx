import { AddForm } from './AddForm'
import { Table } from './Table'
import { ThemeToggle } from './ThemeToggle'
import { useTargets, type Connection } from './useTargets'
import type { Target } from './api'

const connectionText: Record<Connection, string> = {
  connecting: 'Connecting',
  live: 'Live',
  lost: 'Connection lost, retrying',
}

// The headline states the one thing the table is for: what is down.
function headline(targets: Target[]): string {
  const n = targets.length
  const down = targets.filter((t) => t.status === 'down').length
  if (down > 0) return `${down} of ${n} ${n === 1 ? 'URL is' : 'URLs are'} down.`
  if (targets.some((t) => t.status === 'pending')) return `Checking ${n} ${n === 1 ? 'URL' : 'URLs'}…`
  return n === 1 ? 'Your URL is up.' : `All ${n} URLs are up.`
}

export function App() {
  const { targets, loaded, connection } = useTargets()

  return (
    <>
      <header className="top frame">
        <div className="wrap">
          <h1>Uptime Pinger</h1>
          <div className="top-right">
            <span className={`conn conn-${connection}`} role="status">
              {connectionText[connection]}
            </span>
            <ThemeToggle />
          </div>
        </div>
      </header>

      <main className="wrap">
        {loaded && targets.length > 0 && <h2 className="headline">{headline(targets)}</h2>}
        <AddForm />

        {!loaded ? (
          <p className="note" role="status">
            {connection === 'lost'
              ? 'Cannot reach the server. Retrying.'
              : 'Connecting to the server…'}
          </p>
        ) : targets.length === 0 ? (
          <p className="note">Nothing is down, because nothing is watched yet. Add a URL above.</p>
        ) : (
          <Table targets={targets} />
        )}
      </main>

      <footer className="wrap">Checks run on the server, not in your browser.</footer>
    </>
  )
}
