import { useState } from "react"
import { api } from "../api"
import { when } from "../format"

export function ScanPage() {
  const [token, setToken] = useState("")
  const [result, setResult] = useState(null)
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  async function submit(event) {
    event.preventDefault()
    setError("")
    setResult(null)
    setPending(true)
    try {
      setResult(await api("/api/tickets/validate", { method: "POST", body: { token } }))
      setToken("")
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <section className="narrow">
      <h1>Check in</h1>
      <form className="card form" onSubmit={submit}>
        <label>Ticket token or number
          <input value={token} onChange={(e) => setToken(e.target.value)} autoFocus required />
        </label>
        {error && <p className="notice error" role="alert">{error}</p>}
        <button type="submit" disabled={pending}>{pending ? "Checking…" : "Check in"}</button>
      </form>
      {result && (
        <article className={`card ${result.valid ? "ok" : "bad"}`}>
          <h2>{result.valid ? "Welcome in" : "Not admitted"}</h2>
          {result.reason && <p>{result.reason.replaceAll("_", " ")}</p>}
          {result.ticket && (
            <p>{result.ticket.event_title} · {result.ticket.ticket_type} · {result.ticket.ticket_number}<br />{when(result.ticket.starts_at)}</p>
          )}
        </article>
      )}
    </section>
  )
}
