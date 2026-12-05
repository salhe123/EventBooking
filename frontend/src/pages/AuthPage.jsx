import { useEffect, useState } from "react"
import { Link, Navigate, useNavigate } from "react-router-dom"
import { api } from "../api"
import { homeFor, useAuth } from "../auth"
import { when } from "../format"
import { ThemeToggle } from "../theme"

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
  const [shows, setShows] = useState(null)
  const [form, setForm] = useState({
    email: "",
    password: "",
    full_name: "",
    role: "attendee",
    display_name: "",
  })
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  const [showPassword, setShowPassword] = useState(false)

  useEffect(() => {
    let live = true
    api("/api/events", { auth: false })
      .then((page) => {
        if (live) setShows((page.data || []).slice(0, 3))
      })
      .catch(() => {
        if (live) setShows([])
      })
    return () => {
      live = false
    }
  }, [])

  if (user) return <Navigate to={homeFor(user)} replace />

  const lead = shows?.[0]
  const frames = [
    { id: "crowd", title: "In the room", picture: "/posters/crowd.jpg" },
    { id: "lights", title: "On stage", picture: "/posters/concert.jpg" },
    { id: "night", title: "Late shows", picture: "/posters/night.jpg" },
  ]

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
    <section className="gate-screen">
      <aside className="stage">
        <img className="stage-photo" src="/posters/stage.jpg" alt="" />
        <div className="stage-shade" />
        <div className="stage-copy">
          <p className="eyebrow">Addis Ababa</p>
          <h1>{lead ? lead.title : shows ? "Nights worth leaving the house for" : "Tonight"}</h1>
          <p>{lead ? `${lead.venue} · ${when(lead.starts_at)}` : "Concerts, talks, and match days. Tickets in birr."}</p>
        </div>
        <div className="film">
          {frames.map((show) => (
            <figure key={show.id}>
              <img src={show.picture} alt="" />
              <figcaption>{show.title}</figcaption>
            </figure>
          ))}
        </div>
      </aside>
      <div className="gate-panel">
        <div className="gate-tools"><ThemeToggle /></div>
        <img className="gate-watermark" src="/posters/stage.jpg" alt="" />
        <form className="gate-form" onSubmit={submit}>
          <Link to="/events" className="brand gate-brand">EventBooking</Link>
          <h2>{mode === "login" ? "Welcome back" : "Create an account"}</h2>
          <p className="muted">
            {mode === "login"
              ? "Use the email on your tickets, or try a demo desk below."
              : "Attendees can buy immediately. Organizers stay pending until an administrator approves them."}
          </p>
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
          <label>Email<input type="email" autoComplete="email" value={form.email} onChange={(e) => set("email", e.target.value)} required /></label>
          <label>Password
            <span className="secret">
              <input type={showPassword ? "text" : "password"} autoComplete={mode === "login" ? "current-password" : "new-password"} value={form.password} onChange={(e) => set("password", e.target.value)} minLength={8} required />
              <button type="button" className="eye" aria-label={showPassword ? "Hide password" : "Show password"} aria-pressed={showPassword} onClick={() => setShowPassword((open) => !open)}>
                {showPassword ? <EyeOff /> : <Eye />}
              </button>
            </span>
          </label>
          {error && <p className="notice error" role="alert">{error}</p>}
          <button type="submit" disabled={pending}>{pending ? "Please wait…" : mode === "login" ? "Log in" : "Register"}</button>
          <p className="muted">
            {mode === "login" ? <Link to="/register">Create an account</Link> : <Link to="/login">Already registered</Link>}
            {" · "}
            <Link to="/events">Browse events</Link>
          </p>
          {mode === "login" && (
            <div className="demos">
              <p className="muted">Demo password is Password123!.</p>
              {demos.map(([email, label]) => (
                <button key={email} type="button" onClick={() => setForm((current) => ({ ...current, email, password: "Password123!" }))}>
                  {label}
                  <span>{email}</span>
                </button>
              ))}
            </div>
          )}
        </form>
      </div>
    </section>
  )
}

function Eye() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6S2 12 2 12z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  )
}

function EyeOff() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d="M3 3l18 18" />
      <path d="M10.6 6.2A10.7 10.7 0 0 1 12 6c6.5 0 10 6 10 6a18.4 18.4 0 0 1-4.1 4.6" />
      <path d="M6.1 6.7C3.6 8.3 2 12 2 12s3.5 6 10 6c1.3 0 2.5-.2 3.6-.6" />
      <path d="M9.9 9.9a3 3 0 0 0 4.2 4.2" />
    </svg>
  )
}
