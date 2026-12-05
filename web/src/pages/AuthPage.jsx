import { useState } from "react"
import { Link, Navigate, useNavigate } from "react-router-dom"
import { homeFor, useAuth } from "../auth"

const demos = [
  ["admin@brothers.test", "Administrator"],
  ["organizer@brothers.test", "Organizer"],
  ["attendee@brothers.test", "Attendee"],
  ["pos@brothers.test", "Point of sale"],
  ["scanner@brothers.test", "Scanner"],
]

export function AuthPage({ mode }) {
  const { user, login, register } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState({
    email: "",
    password: "",
    full_name: "",
    role: "attendee",
    display_name: "",
  })
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  if (user) return <Navigate to={homeFor(user)} replace />

  function set(key, value) {
    setForm((current) => ({ ...current, [key]: value }))
  }

  async function submit(event) {
    event.preventDefault()
    setError("")
    setPending(true)
    try {
      const next = mode === "login"
        ? await login(form.email, form.password)
        : await register(form)
      navigate(homeFor(next))
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <section className="split">
      <form className="card form" onSubmit={submit}>
        <h1>{mode === "login" ? "Log in" : "Create an account"}</h1>
        {mode === "register" && (
          <>
            <label>Full name<input value={form.full_name} onChange={(e) => set("full_name", e.target.value)} required /></label>
            <label>Role
              <select value={form.role} onChange={(e) => set("role", e.target.value)}>
                <option value="attendee">Attendee</option>
                <option value="organizer">Organizer</option>
              </select>
            </label>
            {form.role === "organizer" && (
              <label>Organization<input value={form.display_name} onChange={(e) => set("display_name", e.target.value)} required /></label>
            )}
          </>
        )}
        <label>Email<input type="email" value={form.email} onChange={(e) => set("email", e.target.value)} required /></label>
        <label>Password<input type="password" value={form.password} onChange={(e) => set("password", e.target.value)} minLength={8} required /></label>
        {error && <p className="notice error" role="alert">{error}</p>}
        <button type="submit" disabled={pending}>{pending ? "Please wait…" : mode === "login" ? "Log in" : "Register"}</button>
        <p className="muted">
          {mode === "login" ? <Link to="/register">Create an account</Link> : <Link to="/login">Already registered</Link>}
        </p>
      </form>
      {mode === "login" && (
        <aside className="card">
          <h2>Demo accounts</h2>
          <p className="muted">Password for every account is Password123!.</p>
          <div className="stack">
            {demos.map(([email, label]) => (
              <button key={email} type="button" className="ghost" onClick={() => setForm((current) => ({ ...current, email, password: "Password123!" }))}>
                {label}
                <span>{email}</span>
              </button>
            ))}
          </div>
        </aside>
      )}
    </section>
  )
}
