import { useEffect, useState } from "react"
import { api } from "../api"
import { when } from "../format"

export function ScanPage() {
  const [token, setToken] = useState("")
  const [result, setResult] = useState(null)
  const [events, setEvents] = useState([])
  const [rows, setRows] = useState([])
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  async function loadAttendance() {
    const page = await api("/api/staff/events")
    const assigned = page.data || []
    setEvents(assigned)
    const lists = await Promise.all(assigned.map((event) => api(`/api/events/${event.id}/attendance`)))
    setRows(lists.flatMap((list, index) => (list.data || []).map((row) => ({ ...row, eventTitle: assigned[index].title }))))
  }

  useEffect(() => {
    loadAttendance().catch((err) => setError(err.message))
  }, [])

  async function submit(event) {
    event.preventDefault()
    setError("")
    setResult(null)
    setPending(true)
    try {
      setResult(await api("/api/tickets/validate", { method: "POST", body: { token } }))
      setToken("")
      await loadAttendance()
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
      <article className="card">
        <h2>Already inside</h2>
        {events.length === 0 && <p className="muted">No events are assigned to this scanner.</p>}
        {rows.map((row) => <p key={row.id}>{row.ticket_number} · {row.eventTitle} · {when(row.checked_in_at)}</p>)}
        {events.length > 0 && rows.length === 0 && <p className="muted">Nobody has checked in yet.</p>}
      </article>
    </section>
  )
}
