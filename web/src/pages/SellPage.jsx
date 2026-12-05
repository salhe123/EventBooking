import { useEffect, useState } from "react"
import { api } from "../api"
import { etb } from "../format"

export function SellPage() {
  const [events, setEvents] = useState([])
  const [eventID, setEventID] = useState("")
  const [types, setTypes] = useState([])
  const [qty, setQty] = useState({})
  const [sale, setSale] = useState(null)
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  useEffect(() => {
    api("/api/staff/events").then((page) => {
      const rows = page.data || []
      setEvents(rows)
      if (rows[0]) setEventID(rows[0].id)
    }).catch((err) => setError(err.message))
  }, [])

  useEffect(() => {
    if (!eventID) return
    api(`/api/events/${eventID}/ticket-types`).then((page) => setTypes(page.data || [])).catch((err) => setError(err.message))
    setQty({})
    setSale(null)
  }, [eventID])

  const total = types.reduce((sum, ticket) => sum + ticket.price_cents * (qty[ticket.id] || 0), 0)

  async function sell(event) {
    event.preventDefault()
    setError("")
    setPending(true)
    try {
      const detail = await api("/api/pos/sales", {
        method: "POST",
        body: {
          event_id: eventID,
          items: types.filter((ticket) => qty[ticket.id] > 0).map((ticket) => ({
            ticket_type_id: ticket.id,
            quantity: qty[ticket.id],
          })),
        },
      })
      setSale(detail)
      setQty({})
      const page = await api(`/api/events/${eventID}/ticket-types`)
      setTypes(page.data || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <section className="narrow">
      <h1>Point of sale</h1>
      <form className="card form" onSubmit={sell}>
        <label>Assigned event
          <select value={eventID} onChange={(e) => setEventID(e.target.value)}>
            {events.map((event) => <option key={event.id} value={event.id}>{event.title}</option>)}
          </select>
        </label>
        {types.map((ticket) => (
          <label key={ticket.id}>{ticket.name} · {etb(ticket.price_cents)} · {ticket.remaining} left
            <input type="number" min="0" max={ticket.remaining} value={qty[ticket.id] || 0} onChange={(e) => setQty((current) => ({ ...current, [ticket.id]: Number(e.target.value) }))} />
          </label>
        ))}
        {error && <p className="notice error" role="alert">{error}</p>}
        <button type="submit" disabled={pending || total === 0}>{pending ? "Recording…" : `Take cash ${etb(total)}`}</button>
      </form>
      {sale && (
        <article className="card">
          <h2>Sale {sale.booking.reference}</h2>
          <p>{sale.tickets.length} tickets issued · {etb(sale.booking.total_cents)}</p>
          {sale.tickets.map((ticket) => <p key={ticket.id} className="token">{ticket.ticket_number} · {ticket.public_token}</p>)}
        </article>
      )}
    </section>
  )
}
