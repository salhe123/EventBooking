import { useEffect, useState } from "react"
import { api, ticketImage } from "../api"
import { etb, when } from "../format"

export function TicketsPage() {
  const [bookings, setBookings] = useState([])
  const [tickets, setTickets] = useState([])
  const [images, setImages] = useState({})
  const [error, setError] = useState("")

  async function load() {
    const [bookingPage, ticketPage] = await Promise.all([
      api("/api/bookings"),
      api("/api/tickets"),
    ])
    setBookings(bookingPage.data || [])
    setTickets(ticketPage.data || [])
  }

  useEffect(() => {
    load().catch((err) => setError(err.message))
  }, [])

  useEffect(() => {
    let live = true
    const created = []
    tickets.forEach((ticket) => {
      ticketImage(ticket.id).then((url) => {
        created.push(url)
        if (live) setImages((current) => ({ ...current, [ticket.id]: url }))
      }).catch(() => {})
    })
    return () => {
      live = false
      created.forEach((url) => URL.revokeObjectURL(url))
    }
  }, [tickets])

  async function finish(booking, outcome) {
    setError("")
    try {
      const detail = booking.payment ? { payment: booking.payment } : await api(`/api/bookings/${booking.id}`)
      const payment = detail.payment || await api(`/api/bookings/${booking.id}/payments`, { method: "POST" })
      await api(`/api/payments/${payment.id}/simulate`, { method: "POST", body: { outcome } })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <section>
      <h1>Your tickets</h1>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="stack">
        {bookings.filter((booking) => booking.status === "pending").map((booking) => (
          <article key={booking.id} className="card row">
            <div>
              <strong>{booking.reference}</strong>
              <p className="muted">Payment still open · {etb(booking.total_cents)}</p>
            </div>
            <div className="actions">
              <button type="button" onClick={() => finish(booking, "success")}>Complete payment</button>
              <button type="button" className="ghost" onClick={() => finish(booking, "failure")}>Release seats</button>
            </div>
          </article>
        ))}
        {tickets.map((ticket) => (
          <article key={ticket.id} className="ticket wide">
              {images[ticket.id] && <img src={images[ticket.id]} alt={`QR code for ${ticket.ticket_number}`} />}
            <div>
              <span className="pill">{ticket.status}</span>
              <h2>{ticket.event_title}</h2>
              <p>{ticket.ticket_type} · {ticket.ticket_number}</p>
              <p className="muted">{ticket.venue} · {when(ticket.starts_at)}</p>
              <p className="token">{ticket.public_token}</p>
            </div>
          </article>
        ))}
        {tickets.length === 0 && <p className="muted">Confirmed tickets will appear here with a QR code.</p>}
      </div>
    </section>
  )
}
