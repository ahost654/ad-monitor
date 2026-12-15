import { useEffect, useState, type ReactNode } from 'react'
import { ThemeContext, type Theme } from '@/hooks/use-theme'

const STORAGE_KEY = 'atm-theme'

function readInitialTheme(): Theme {
  if (typeof window === 'undefined') return 'dark'
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY)
    if (stored === 'light' || stored === 'dark') return stored
  } catch {
    // ignore storage access issues
  }
  return 'dark'
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>(readInitialTheme)

  useEffect(() => {
    const root = document.documentElement
    root.classList.remove('light', 'dark')
    root.classList.add(theme)
    try {
      window.localStorage.setItem(STORAGE_KEY, theme)
    } catch {
      // ignore
    }
  }, [theme])

  return (
    <ThemeContext.Provider value={{ resolvedTheme: theme, setTheme: setThemeState }}>
      {children}
    </ThemeContext.Provider>
  )
}
