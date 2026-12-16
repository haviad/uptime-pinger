import { useState, type FormEvent } from 'react'
import { addTarget } from './api'

export function AddForm() {
  const [url, setUrl] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      await addTarget(url)
      setUrl('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not add the URL.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="add" onSubmit={submit}>
      <label htmlFor="url">URL to check</label>
      <div className="add-row">
        <input
          id="url"
          type="text"
          inputMode="url"
          autoComplete="off"
          placeholder="https://example.org"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          aria-describedby={error ? 'add-error' : undefined}
          aria-invalid={error ? true : undefined}
        />
        <button type="submit" className="btn btn-primary" disabled={busy || url.trim() === ''}>
          {busy ? 'Adding…' : 'Add URL'}
        </button>
      </div>
      {error && (
        <p id="add-error" className="form-error" role="alert">
          {error}
        </p>
      )}
    </form>
  )
}
