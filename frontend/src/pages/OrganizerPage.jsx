import { useEffect, useState } from "react"
import { api } from "../api"
import { useAuth } from "../auth"
import { EventEditor, TicketEditor } from "./EventEditor"
import { birrToCents, etb, rfc3339, tomorrowEvening, when } from "../format"
import { coverFor } from "../posters"

const blankEvent = () => ({
  title: "",
  description: "",
  category: "concert",
  venue: "",
  ...tomorrowEvening(),
})

export function OrganizerPage() {
  const { user } = useAuth()
  const approved = user.organizer?.status === "approved"
  const [tab, setTab] = useState("events")
  if (!approved) {
    return (
      <section className="narrow">
        <h1>{user.organizer?.display_name || "Organizer"}</h1>
        <p className="notice">This organizer is {user.organizer?.status || "not ready"}. An administrator has to approve the account before events and payouts are available.</p>
      </section>
    )
  }
  return (
    <section>
      <div className="heading">
        <h1>{user.organizer.display_name}</h1>
        <div className="tabs">
          {["events", "money", "staff"].map((item) => (
            <button key={item} type="button" className={tab === item ? "on" : "ghost"} onClick={() => setTab(item)}>{item}</button>
          ))}
        </div>
      </div>
      {tab === "events" && <EventsPanel />}
      {tab === "money" && <MoneyPanel />}
      {tab === "staff" && <StaffPanel />}
    </section>
  )
}

function EventsPanel() {
  const [events, setEvents] = useState([])
  const [form, setForm] = useState(blankEvent)
  const [error, setError] = useState("")

  async function load() {
    const page = await api("/api/organizer/events")
    setEvents(page.data || [])
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  function set(key, value) {
    setForm((current) => ({ ...current, [key]: value }))
  }

  async function create(event) {
    event.preventDefault()
    setError("")
    try {
      await api("/api/events", {
        method: "POST",
        body: {
          ...form,
          starts_at: rfc3339(form.starts_at),
          ends_at: rfc3339(form.ends_at),
        },
      })
      setForm(blankEvent())
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function change(id, action) {
    setError("")
    try {
      await api(`/api/events/${id}/${action}`, { method: "POST" })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="split">
      <div className="stack">
        {error && <p className="notice error" role="alert">{error}</p>}
        {events.map((event) => <EventCard key={event.id} event={event} onChange={change} onSaved={load} />)}
        {events.length === 0 && <p className="muted">No events yet.</p>}
      </div>
      <form className="card form" onSubmit={create}>
        <h2>New draft</h2>
        <label>Title<input value={form.title} onChange={(e) => set("title", e.target.value)} required /></label>
        <label>Description<textarea value={form.description} onChange={(e) => set("description", e.target.value)} required /></label>
        <label>Category
          <select value={form.category} onChange={(e) => set("category", e.target.value)}>
            {["concert", "conference", "workshop", "sports", "other"].map((item) => <option key={item}>{item}</option>)}
          </select>
        </label>
        <label>Venue<input value={form.venue} onChange={(e) => set("venue", e.target.value)} required /></label>
        <label>Starts<input type="datetime-local" value={form.starts_at} onChange={(e) => set("starts_at", e.target.value)} required /></label>
        <label>Ends<input type="datetime-local" value={form.ends_at} onChange={(e) => set("ends_at", e.target.value)} required /></label>
        <button type="submit">Save draft</button>
      </form>
    </div>
  )
}

function EventCard({ event, onChange, onSaved }) {
  const [types, setTypes] = useState([])
  const [editingEvent, setEditingEvent] = useState(false)
  const [editingTicket, setEditingTicket] = useState("")
  const [attendance, setAttendance] = useState(null)
  const [form, setForm] = useState({
    name: "General",
    price: "500.00",
    total_quantity: 50,
    max_per_purchase: 6,
    sale_starts_at: tomorrowEvening().sale_starts_at,
    sale_ends_at: tomorrowEvening().sale_ends_at,
  })
  const [error, setError] = useState("")

  async function loadTypes() {
    const page = await api(`/api/events/${event.id}/ticket-types`)
    setTypes(page.data || [])
  }
  useEffect(() => { loadTypes().catch((err) => setError(err.message)) }, [event.id])

  async function addTicket(submit) {
    submit.preventDefault()
    const price = birrToCents(form.price)
    if (price == null) {
      setError("Enter a price like 500.00")
      return
    }
    setError("")
    try {
      await api(`/api/events/${event.id}/ticket-types`, {
        method: "POST",
        body: {
          name: form.name,
          price_cents: price,
          total_quantity: Number(form.total_quantity),
          max_per_purchase: Number(form.max_per_purchase),
          sale_starts_at: rfc3339(form.sale_starts_at),
          sale_ends_at: rfc3339(form.sale_ends_at),
        },
      })
      await loadTypes()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <article className="card">
      <div className="row">
        <div className="identity">
          <img className="thumb" src={coverFor(event)} alt="" />
          <div>
            <span className="pill">{event.status}</span>
            <h2>{event.title}</h2>
            <p className="muted">{event.venue} · {when(event.starts_at)} · {event.tickets_remaining} left</p>
          </div>
        </div>
        <div className="actions">
          <button type="button" className="ghost" onClick={() => {
            if (attendance) { setAttendance(null); return }
            api(`/api/events/${event.id}/attendance`).then((page) => setAttendance(page.data || [])).catch((err) => setError(err.message))
          }}>Attendance</button>
          {event.status !== "cancelled" && <button type="button" className="ghost" onClick={() => setEditingEvent((open) => !open)}>Edit</button>}
          {event.status === "draft" && <button type="button" onClick={() => onChange(event.id, "publish")}>Publish</button>}
          {event.status !== "cancelled" && <button type="button" className="ghost" onClick={() => onChange(event.id, "cancel")}>Cancel</button>}
        </div>
      </div>
      {attendance && (
        <div className="stack">
          {attendance.length === 0 && <p className="muted">Nobody has checked in yet.</p>}
          {attendance.map((row) => <p key={row.id}>{row.ticket_number} · {when(row.checked_in_at)}</p>)}
        </div>
      )}
      {editingEvent && (
        <EventEditor event={event} onCancel={() => setEditingEvent(false)} onSaved={() => { setEditingEvent(false); onSaved() }} />
      )}
      {types.map((ticket) => (
        <div key={ticket.id}>
          <div className="row">
            <p>{ticket.name} · {etb(ticket.price_cents)} · sold {ticket.sold_quantity}/{ticket.total_quantity}</p>
            {event.status !== "cancelled" && (
              <button type="button" className="ghost" onClick={() => setEditingTicket(editingTicket === ticket.id ? "" : ticket.id)}>Edit</button>
            )}
          </div>
          {editingTicket === ticket.id && (
            <TicketEditor ticket={ticket} onCancel={() => setEditingTicket("")} onSaved={() => { setEditingTicket(""); loadTypes() }} />
          )}
        </div>
      ))}
      {error && <p className="notice error" role="alert">{error}</p>}
      {event.status !== "cancelled" && (
        <form className="inline" onSubmit={addTicket}>
          <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} aria-label="Ticket name" />
          <input value={form.price} onChange={(e) => setForm({ ...form, price: e.target.value })} aria-label="Price in birr" />
          <input type="number" min="1" value={form.total_quantity} onChange={(e) => setForm({ ...form, total_quantity: e.target.value })} aria-label="Quantity" />
          <button type="submit">Add tickets</button>
        </form>
      )}
    </article>
  )
}

function MoneyPanel() {
  const [balance, setBalance] = useState(null)
  const [dash, setDash] = useState(null)
  const [accounts, setAccounts] = useState([])
  const [payouts, setPayouts] = useState([])
  const [ledger, setLedger] = useState([])
  const [account, setAccount] = useState({ label: "Main", account_name: "", account_number: "", bank_name: "" })
  const [request, setRequest] = useState({ payout_account_id: "", amount: "" })
  const [error, setError] = useState("")

  async function load() {
    const [nextBalance, nextDash, nextAccounts, nextPayouts, nextLedger] = await Promise.all([
      api("/api/organizer/balance"),
      api("/api/dashboard"),
      api("/api/organizer/payout-accounts"),
      api("/api/organizer/payouts"),
      api("/api/organizer/ledger"),
    ])
    setBalance(nextBalance)
    setDash(nextDash)
    setAccounts(nextAccounts.data || [])
    setPayouts(nextPayouts.data || [])
    setLedger(nextLedger.data || [])
    setRequest((current) => ({ ...current, payout_account_id: current.payout_account_id || nextAccounts.data?.[0]?.id || "" }))
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  async function saveAccount(event) {
    event.preventDefault()
    setError("")
    try {
      await api("/api/organizer/payout-accounts", { method: "POST", body: account })
      setAccount({ label: "Main", account_name: "", account_number: "", bank_name: "" })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function askPayout(event) {
    event.preventDefault()
    const amount = birrToCents(request.amount)
    if (amount == null) {
      setError("Enter an amount like 100.00")
      return
    }
    setError("")
    try {
      await api("/api/organizer/payouts", {
        method: "POST",
        body: { payout_account_id: request.payout_account_id, amount_cents: amount },
      })
      setRequest((current) => ({ ...current, amount: "" }))
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="stack">
      {error && <p className="notice error" role="alert">{error}</p>}
      {balance && (
        <div className="stats">
          <Stat label="Gross sales" value={etb(balance.gross_sales_cents)} />
          <Stat label="Platform fees" value={etb(balance.platform_fees_cents)} />
          <Stat label="Pending" value={etb(balance.pending_payouts_cents)} />
          <Stat label="Available" value={etb(balance.available_cents)} />
        </div>
      )}
      {dash && (
        <div className="stats">
          <Stat label="Events" value={dash.total_events} />
          <Stat label="Tickets sold" value={dash.total_tickets_sold} />
          <Stat label="Online sales" value={etb(dash.online_sales_cents)} />
          <Stat label="Point of sale" value={etb(dash.pos_sales_cents)} />
          <Stat label="Net payable" value={etb(dash.net_payable_income_cents)} />
        </div>
      )}
      <div className="split">
        <form className="card form" onSubmit={saveAccount}>
          <h2>Payout account</h2>
          {["label", "account_name", "account_number", "bank_name"].map((key) => (
            <label key={key}>{key.replaceAll("_", " ")}
              <input value={account[key]} onChange={(e) => setAccount({ ...account, [key]: e.target.value })} required />
            </label>
          ))}
          <button type="submit">Save account</button>
        </form>
        <form className="card form" onSubmit={askPayout}>
          <h2>Request a payout</h2>
          <label>Account
            <select value={request.payout_account_id} onChange={(e) => setRequest({ ...request, payout_account_id: e.target.value })}>
              {accounts.map((item) => <option key={item.id} value={item.id}>{item.label} · {item.bank_name}</option>)}
            </select>
          </label>
          <label>Amount in ETB<input value={request.amount} onChange={(e) => setRequest({ ...request, amount: e.target.value })} placeholder="100.00" required /></label>
          <button type="submit" disabled={!request.payout_account_id}>Request</button>
          {payouts.map((item) => <p key={item.id}>{etb(item.amount_cents)} · {item.status}</p>)}
        </form>
      </div>
      <article className="card">
        <h2>Ledger</h2>
        {ledger.map((line) => (
          <p key={line.id}>{line.entry_type} · {line.direction} · {etb(line.amount_cents)}</p>
        ))}
        {ledger.length === 0 && <p className="muted">No ledger lines yet.</p>}
      </article>
    </div>
  )
}

function StaffPanel() {
  const [events, setEvents] = useState([])
  const [staff, setStaff] = useState([])
  const [form, setForm] = useState({ kind: "scanner", email: "", password: "Password123!", full_name: "", event_ids: [] })
  const [error, setError] = useState("")

  async function load() {
    const [eventPage, staffPage] = await Promise.all([api("/api/organizer/events"), api("/api/organizer/staff")])
    setEvents(eventPage.data || [])
    setStaff(staffPage.data || [])
  }
  useEffect(() => { load().catch((err) => setError(err.message)) }, [])

  function toggle(id) {
    setForm((current) => ({
      ...current,
      event_ids: current.event_ids.includes(id) ? current.event_ids.filter((item) => item !== id) : [...current.event_ids, id],
    }))
  }

  async function create(event) {
    event.preventDefault()
    setError("")
    try {
      await api("/api/organizer/staff", { method: "POST", body: form })
      setForm({ kind: "scanner", email: "", password: "Password123!", full_name: "", event_ids: [] })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="split">
      <div className="stack">
        {staff.map((account) => (
          <StaffAssignment key={account.id} account={account} events={events} onSaved={load} />
        ))}
      </div>
      <form className="card form" onSubmit={create}>
        <h2>New staff account</h2>
        <label>Kind
          <select value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
            <option value="scanner">Scanner</option>
            <option value="pos">Point of sale</option>
          </select>
        </label>
        <label>Full name<input value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} required /></label>
        <label>Email<input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required /></label>
        <label>Password<input value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} minLength={8} required /></label>
        <fieldset>
          <legend>Assigned events</legend>
          {events.map((event) => (
            <label key={event.id} className="check">
              <input type="checkbox" checked={form.event_ids.includes(event.id)} onChange={() => toggle(event.id)} />
              {event.title}
            </label>
          ))}
        </fieldset>
        {error && <p className="notice error" role="alert">{error}</p>}
        <button type="submit">Create account</button>
      </form>
    </div>
  )
}

function StaffAssignment({ account, events, onSaved }) {
  const [ids, setIds] = useState(account.event_ids || [])
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  function toggle(id) {
    setIds((current) => current.includes(id) ? current.filter((item) => item !== id) : [...current, id])
  }

  async function save(event) {
    event.preventDefault()
    setError("")
    setPending(true)
    try {
      await api(`/api/organizer/staff/${account.id}/events`, { method: "POST", body: { event_ids: ids } })
      await onSaved()
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <form className="card form" onSubmit={save}>
      <strong>{account.full_name}</strong>
      <p className="muted">{account.kind} · {account.email}</p>
      {events.map((event) => (
        <label key={event.id} className="check">
          <input type="checkbox" checked={ids.includes(event.id)} onChange={() => toggle(event.id)} />
          {event.title}
        </label>
      ))}
      {events.length === 0 && <p className="muted">Create an event before assigning staff.</p>}
      {error && <p className="notice error" role="alert">{error}</p>}
      <button type="submit" disabled={pending}>{pending ? "Saving…" : "Save assignments"}</button>
    </form>
  )
}

function Stat({ label, value }) {
  return <article className="stat"><span>{label}</span><strong>{value}</strong></article>
}
