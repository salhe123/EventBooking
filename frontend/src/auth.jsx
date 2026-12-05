import { createContext, useContext, useEffect, useState } from "react"
import { api, clearToken, setToken, token } from "./api"

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    let live = true
    if (!token()) {
      setReady(true)
      return undefined
    }
    api("/api/auth/me")
      .then((me) => {
        if (live) setUser(me)
      })
      .catch(() => {
        clearToken()
        if (live) setUser(null)
      })
      .finally(() => {
        if (live) setReady(true)
      })
    return () => {
      live = false
    }
  }, [])

  async function login(email, password) {
    const session = await api("/api/auth/login", {
      method: "POST",
      body: { email, password },
      auth: false,
    })
    setToken(session.token)
    setUser(session.user)
    return session.user
  }

  async function register(body) {
    await api("/api/auth/register", { method: "POST", body, auth: false })
    return login(body.email, body.password)
  }

  function logout() {
    clearToken()
    setUser(null)
  }

  async function refresh() {
    const me = await api("/api/auth/me")
    setUser(me)
    return me
  }

  return <AuthContext.Provider value={{ user, ready, login, register, logout, refresh }}>{children}</AuthContext.Provider>
}

export function useAuth() {
  return useContext(AuthContext)
}

export function homeFor(user) {
  switch (user?.role) {
    case "organizer":
      return "/organize"
    case "pos":
      return "/sell"
    case "scanner":
      return "/scan"
    case "admin":
      return "/admin"
    default:
      return "/events"
  }
}
