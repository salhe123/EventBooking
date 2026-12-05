import { useEffect, useState } from "react"
import { Link, useNavigate, useParams } from "react-router-dom"
import { api } from "../api"
import { useAuth } from "../auth"
import { etb, when } from "../format"
import { coverFor } from "../posters"

function saleOpen(ticket) {
  const now = Date.now()
  return now >= new Date(ticket.sale_starts_at).getTime() && now <= new Date(ticket.sale_ends_at).getTime()
}

export function EventPage() {
  const { id } = useParams()
  const { user } = useAuth()
  const navigate = useNavigate()
  const [event, setEvent] = useState(null)
  const [types, setTypes] = useState([])
  const [qty, setQty] = useState({})
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  useEffect(() => {
    let live = true
    Promise.all([
      api(`/api/events/${id}`),
      api(`/api/events/${id}/ticket-types`, { auth: false }),
    ]).then(([loaded, tickets]) => {
      if (!live) return
      setEvent(loaded)
      setTypes(tickets.data || [])
    }).catch((err) => {
      if (live) setError(err.message)
    })
    return () => {
      live = false
    }
  }, [id])

  const total = types.reduce((sum, ticket) => sum + (saleOpen(ticket) ? ticket.price_cents * (qty[ticket.id] || 0) : 0), 0)
  const selected = types.filter((ticket) => saleOpen(ticket) && (qty[ticket.id] || 0) > 0)

  async function buy(outcome) {
    setError("")
    setPending(true)
    try {
      const detail = await api("/api/bookings", {
        method: "POST",
        body: {
          event_id: id,
          items: selected.map((ticket) => ({ ticket_type_id: ticket.id, quantity: qty[ticket.id] })),
        },
      })
      const payment = await api(`/api/bookings/${detail.booking.id}/payments`, { method: "POST" })
      await api(`/api/payments/${payment.id}/simulate`, { method: "POST", body: { outcome } })
      navigate("/tickets")
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  if (!event && !error) return <p className="muted">Loading…</p>
  if (!event) return <p className="notice error" role="alert">{error}</p>

  return (
    <article>
      <header className="billboard">
        <img src={coverFor(event)} alt="" />
        <div>
          <p className="eyebrow">{event.category}</p>
          <h1>{event.title}</h1>
          <p>{event.venue} · {when(event.starts_at)}</p>
        </div>
      </header>
      <div className="event">
      <div>
        <p>{event.description}</p>
        <p className="muted">{event.venue} · {when(event.starts_at)} to {when(event.ends_at)}</p>
        <p className="muted">{event.tickets_remaining} seats still available. The price you pay is the ticket price. The platform fee comes out of the organizer’s proceeds.</p>
      </div>
      <section className="card">
        <h2>Tickets</h2>
        {types.map((ticket) => (
          <div key={ticket.id} className="row">
            <div>
              <strong>{ticket.name}</strong>
              <p className="muted">{etb(ticket.price_cents)} · {ticket.remaining} left · up to {ticket.max_per_purchase}</p>
              <p className="muted">{saleOpen(ticket) ? `On sale until ${when(ticket.sale_ends_at)}` : "Sales are closed for this ticket"}</p>
            </div>
            <input
              type="number"
              min="0"
              max={Math.min(ticket.remaining, ticket.max_per_purchase)}
              disabled={!saleOpen(ticket)}
              value={qty[ticket.id] || 0}
              onChange={(e) => setQty((current) => ({ ...current, [ticket.id]: Number(e.target.value) }))}
            />
          </div>
        ))}
        {types.length === 0 && <p className="muted">No ticket types are on sale.</p>}
        <p className="total">Total {etb(total)}</p>
        {error && <p className="notice error" role="alert">{error}</p>}
        {user?.role === "attendee" ? (
          <div className="actions">
            <button type="button" disabled={pending || total === 0} onClick={() => buy("success")}>Pay {etb(total)}</button>
            <button type="button" className="ghost" disabled={pending || total === 0} onClick={() => buy("failure")}>Simulate a failed payment</button>
          </div>
        ) : (
          <p className="muted">{user ? "Only an attendee can buy tickets online." : <Link to="/login">Log in as an attendee to buy</Link>}</p>
        )}
      </section>
      </div>
    </article>
  )
}
