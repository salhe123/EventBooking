import { createContext, useContext, useEffect, useMemo, useState } from "react"

const KEY = "eventbooking.theme"
const ThemeContext = createContext(null)

export function readTheme() {
  const saved = localStorage.getItem(KEY)
  if (saved === "light" || saved === "night") return saved
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "night" : "light"
}

export function ThemeProvider({ children }) {
  const [theme, setTheme] = useState(readTheme)

  useEffect(() => {
    document.documentElement.dataset.theme = theme
    localStorage.setItem(KEY, theme)
  }, [theme])

  const value = useMemo(() => ({
    theme,
    toggle() {
      setTheme((current) => (current === "night" ? "light" : "night"))
    },
  }), [theme])

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
}

export function useTheme() {
  return useContext(ThemeContext)
}

export function ThemeToggle() {
  const { theme, toggle } = useTheme()
  const night = theme === "night"
  return (
    <button type="button" className="ghost icon-btn" onClick={toggle} aria-label={night ? "Use light theme" : "Use night theme"}>
      {night ? <Sun /> : <Moon />}
    </button>
  )
}

function Moon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d="M16 3.2A8.5 8.5 0 1 0 20.8 16 7 7 0 0 1 16 3.2z" />
    </svg>
  )
}

function Sun() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2.5M12 19.5V22M2 12h2.5M19.5 12H22M4.9 4.9l1.8 1.8M17.3 17.3l1.8 1.8M19.1 4.9l-1.8 1.8M6.7 17.3l-1.8 1.8" />
    </svg>
  )
}
