import { useState } from "react"
import { api } from "../api"
import { birrToCents, centsToBirr, localInput, rfc3339 } from "../format"

const categories = ["concert", "conference", "workshop", "sports", "other"]

export function EventEditor({ event, onSaved, onCancel }) {
  const [form, setForm] = useState({
    title: event.title,
    description: event.description,
    category: event.category,
    venue: event.venue,
    starts_at: localInput(event.starts_at),
    ends_at: localInput(event.ends_at),
    image_url: event.image_url || "",
  })
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  function set(key, value) {
    setForm((current) => ({ ...current, [key]: value }))
  }

  async function save(submit) {
    submit.preventDefault()
    setError("")
    setPending(true)
    try {
      await api(`/api/events/${event.id}`, {
        method: "PATCH",
        body: {
          ...form,
          starts_at: rfc3339(form.starts_at),
          ends_at: rfc3339(form.ends_at),
        },
      })
      onSaved()
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <form className="form" onSubmit={save}>
      <label>Title<input value={form.title} onChange={(e) => set("title", e.target.value)} required /></label>
      <label>Description<textarea value={form.description} onChange={(e) => set("description", e.target.value)} required /></label>
      <label>Category
        <select value={form.category} onChange={(e) => set("category", e.target.value)}>
          {categories.map((item) => <option key={item}>{item}</option>)}
        </select>
      </label>
      <label>Venue<input value={form.venue} onChange={(e) => set("venue", e.target.value)} required /></label>
      <label>Starts<input type="datetime-local" value={form.starts_at} onChange={(e) => set("starts_at", e.target.value)} required /></label>
      <label>Ends<input type="datetime-local" value={form.ends_at} onChange={(e) => set("ends_at", e.target.value)} required /></label>
      <label>Image URL<input value={form.image_url} onChange={(e) => set("image_url", e.target.value)} /></label>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="actions">
        <button type="submit" disabled={pending}>{pending ? "Saving…" : "Save event"}</button>
        <button type="button" className="ghost" onClick={onCancel}>Close</button>
      </div>
    </form>
  )
}

export function TicketEditor({ ticket, onSaved, onCancel }) {
  const [form, setForm] = useState({
    name: ticket.name,
    price: centsToBirr(ticket.price_cents),
    total_quantity: ticket.total_quantity,
    max_per_purchase: ticket.max_per_purchase,
    sale_starts_at: localInput(ticket.sale_starts_at),
    sale_ends_at: localInput(ticket.sale_ends_at),
  })
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)

  function set(key, value) {
    setForm((current) => ({ ...current, [key]: value }))
  }

  async function save(submit) {
    submit.preventDefault()
    const price = birrToCents(form.price)
    if (price == null) {
      setError("Enter a price like 500.00")
      return
    }
    setError("")
    setPending(true)
    try {
      await api(`/api/ticket-types/${ticket.id}`, {
        method: "PATCH",
        body: {
          name: form.name,
          price_cents: price,
          total_quantity: Number(form.total_quantity),
          max_per_purchase: Number(form.max_per_purchase),
          sale_starts_at: rfc3339(form.sale_starts_at),
          sale_ends_at: rfc3339(form.sale_ends_at),
        },
      })
      onSaved()
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  return (
    <form className="form" onSubmit={save}>
      <label>Name<input value={form.name} onChange={(e) => set("name", e.target.value)} required /></label>
      <label>Price in ETB<input value={form.price} onChange={(e) => set("price", e.target.value)} required /></label>
      <label>Quantity<input type="number" min={ticket.sold_quantity} value={form.total_quantity} onChange={(e) => set("total_quantity", e.target.value)} required /></label>
      <label>Maximum per purchase<input type="number" min="1" value={form.max_per_purchase} onChange={(e) => set("max_per_purchase", e.target.value)} required /></label>
      <label>Sale starts<input type="datetime-local" value={form.sale_starts_at} onChange={(e) => set("sale_starts_at", e.target.value)} required /></label>
      <label>Sale ends<input type="datetime-local" value={form.sale_ends_at} onChange={(e) => set("sale_ends_at", e.target.value)} required /></label>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="actions">
        <button type="submit" disabled={pending}>{pending ? "Saving…" : "Save tickets"}</button>
        <button type="button" className="ghost" onClick={onCancel}>Close</button>
      </div>
    </form>
  )
}
