import { useState } from "react"
import { useAuth } from "../auth"
import { api } from "../api"

export function AccountPage() {
  const { user, refresh } = useAuth()
  const [name, setName] = useState(user.full_name)
  const [error, setError] = useState("")
  const [saved, setSaved] = useState(false)
  const [pending, setPending] = useState(false)

  async function save(event) {
    event.preventDefault()
    setError("")
    setSaved(false)
    setPending(true)
    try {
      await api("/api/auth/me", { method: "PATCH", body: { full_name: name } })
      await refresh()
      setSaved(true)
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <section className="narrow">
      <h1>Your account</h1>
      <form className="card form" onSubmit={save}>
        <p className="muted">{user.email} · {user.role}</p>
        {user.organizer && <p className="muted">{user.organizer.display_name} · {user.organizer.status}</p>}
        <label>Full name
          <input value={name} onChange={(e) => setName(e.target.value)} minLength={2} required />
        </label>
        {error && <p className="notice error" role="alert">{error}</p>}
        {saved && <p className="notice">Name saved.</p>}
        <button type="submit" disabled={pending}>{pending ? "Saving…" : "Save name"}</button>
      </form>
    </section>
  )
}
