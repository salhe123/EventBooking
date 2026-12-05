import { useEffect, useState } from "react"
import { api } from "../api"
import { etb, percentFromBps, when } from "../format"

export function AdminPage() {
  const [tab, setTab] = useState("overview")
  return (
    <section>
      <div className="heading">
        <h1>Administration</h1>
        <div className="tabs">
          {["overview", "organizers", "events", "payouts", "ledger"].map((item) => (
            <button key={item} type="button" className={tab === item ? "on" : "ghost"} onClick={() => setTab(item)}>{item}</button>
          ))}
        </div>
      </div>
      {tab === "overview" && <Overview />}
      {tab === "organizers" && <Organizers />}
      {tab === "events" && <Events />}
      {tab === "payouts" && <Payouts />}
      {tab === "ledger" && <Ledger />}
    </section>
  )
}

function Overview() {
  const [dash, setDash] = useState(null)
  const [settings, setSettings] = useState(null)
  const [fee, setFee] = useState("")
  const [error, setError] = useState("")

  async function load() {
    const [nextDash, nextSettings] = await Promise.all([api("/api/dashboard"), api("/api/admin/settings")])
    setDash(nextDash)
    setSettings(nextSettings)
    setFee(String(nextSettings.fee_bps))
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  async function save(event) {
    event.preventDefault()
    setError("")
    try {
      setSettings(await api("/api/admin/settings", { method: "PATCH", body: { fee_bps: Number(fee) } }))
    } catch (err) {
      setError(err.message)
    }
  }

  if (!dash) return error ? <p className="notice error" role="alert">{error}</p> : <p className="muted">Loading…</p>
  return (
    <div className="stack">
      <div className="stats">
        <Stat label="Organizers" value={dash.total_organizers} />
        <Stat label="Events" value={dash.total_events} />
        <Stat label="Tickets sold" value={dash.total_tickets_sold} />
        <Stat label="Gross revenue" value={etb(dash.total_ticket_revenue_cents)} />
        <Stat label="Platform fees" value={etb(dash.total_platform_fees_cents)} />
        <Stat label="Pending payouts" value={dash.pending_payout_requests} />
      </div>
      <form className="card form inline" onSubmit={save}>
        <label>Fee basis points
          <input value={fee} onChange={(e) => setFee(e.target.value)} />
        </label>
        <button type="submit">Update fee</button>
        {settings && <p className="muted">{settings.fee_bps} bps is {percentFromBps(settings.fee_bps)}, taken from the organizer.</p>}
        {error && <p className="notice error" role="alert">{error}</p>}
      </form>
    </div>
  )
}

function Organizers() {
  const [rows, setRows] = useState([])
  const [error, setError] = useState("")
  async function load() {
    const page = await api("/api/admin/organizers")
    setRows(page.data || [])
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  async function review(id, action) {
    setError("")
    try {
      await api(`/api/admin/organizers/${id}/${action}`, { method: "POST", body: { note: action } })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="stack">
      {error && <p className="notice error" role="alert">{error}</p>}
      {rows.map((row) => (
        <article key={row.id} className="card row">
          <div>
            <strong>{row.display_name}</strong>
            <p className="muted">{row.status}{row.review_note ? ` · ${row.review_note}` : ""}</p>
          </div>
          {row.status === "pending" && (
            <div className="actions">
              <button type="button" onClick={() => review(row.id, "approve")}>Approve</button>
              <button type="button" className="ghost" onClick={() => review(row.id, "reject")}>Reject</button>
            </div>
          )}
        </article>
      ))}
    </div>
  )
}

function Events() {
  const [rows, setRows] = useState([])
  const [error, setError] = useState("")
  useEffect(() => {
    api("/api/admin/events").then((page) => setRows(page.data || [])).catch((err) => setError(err.message))
  }, [])
  return (
    <div className="stack">
      {error && <p className="notice error" role="alert">{error}</p>}
      {rows.map((event) => (
        <article key={event.id} className="card">
          <span className="pill">{event.status}</span>
          <h2>{event.title}</h2>
          <p className="muted">{event.venue} · {when(event.starts_at)} · {event.tickets_remaining} left</p>
        </article>
      ))}
      {rows.length === 0 && !error && <p className="muted">No events yet.</p>}
    </div>
  )
}

function Payouts() {
  const [rows, setRows] = useState([])
  const [error, setError] = useState("")
  async function load() {
    const page = await api("/api/admin/payouts")
    setRows(page.data || [])
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  async function decide(id, action) {
    setError("")
    try {
      await api(`/api/admin/payouts/${id}/${action}`, { method: "POST", body: { note: action } })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="stack">
      {error && <p className="notice error" role="alert">{error}</p>}
      {rows.map((row) => (
        <article key={row.id} className="card row">
          <div>
            <strong>{etb(row.amount_cents)}</strong>
            <p className="muted">{row.status} · {when(row.requested_at)}</p>
          </div>
          {row.status === "pending" && (
            <div className="actions">
              <button type="button" onClick={() => decide(row.id, "approve")}>Approve</button>
              <button type="button" className="ghost" onClick={() => decide(row.id, "reject")}>Reject</button>
            </div>
          )}
        </article>
      ))}
      {rows.length === 0 && <p className="muted">No payout requests.</p>}
    </div>
  )
}

function Ledger() {
  const [rows, setRows] = useState([])
  const [balances, setBalances] = useState([])
  const [error, setError] = useState("")
  useEffect(() => {
    Promise.all([api("/api/admin/ledger"), api("/api/admin/balances")])
      .then(([ledger, balancePage]) => {
        setRows(ledger.data || [])
        setBalances(balancePage.data || [])
      })
      .catch((err) => setError(err.message))
  }, [])
  return (
    <div className="split">
      <article className="card">
        <h2>Balances</h2>
        {balances.map((row) => (
          <p key={row.organizer_id}><strong>{row.display_name}</strong> · {row.status} · available {etb(row.available_cents)}</p>
        ))}
      </article>
      <article className="card">
        <h2>Ledger</h2>
        {error && <p className="notice error" role="alert">{error}</p>}
        {rows.map((line) => (
          <p key={line.id}>{line.entry_type} · {line.direction} · {etb(line.amount_cents)} · {when(line.created_at)}</p>
        ))}
      </article>
    </div>
  )
}

function Stat({ label, value }) {
  return <article className="stat"><span>{label}</span><strong>{value}</strong></article>
}
