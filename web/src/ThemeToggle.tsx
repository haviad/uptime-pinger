import { useState } from 'react'

type Theme = 'light' | 'dark'

const current = (): Theme => (document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light')

export function ThemeToggle() {
  const [theme, setTheme] = useState<Theme>(current)

  const toggle = () => {
    const next: Theme = theme === 'dark' ? 'light' : 'dark'
    document.documentElement.dataset.theme = next
    try {
      localStorage.setItem('theme', next)
    } catch {
      // Private mode can block storage. The theme still applies for this visit.
    }
    setTheme(next)
  }

  return (
    <button type="button" className="btn btn-quiet" aria-pressed={theme === 'dark'} onClick={toggle}>
      Dark mode: {theme === 'dark' ? 'on' : 'off'}
    </button>
  )
}
