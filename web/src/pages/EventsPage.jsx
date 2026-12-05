import { useEffect, useState } from "react"
import { Link } from "react-router-dom"
import { api } from "../api"
import { when } from "../format"

const categories = ["", "concert", "conference", "workshop", "sports", "other"]

export function EventsPage() {
  const [query, setQuery] = useState("")
  const [category, setCategory] = useState("")
  const [page, setPage] = useState(null)
  const [error, setError] = useState("")

  useEffect(() => {
    const params = new URLSearchParams()
    if (query) params.set("q", query)
    if (category) params.set("category", category)
    const timer = setTimeout(() => {
      api(`/api/events?${params}`, { auth: false })
        .then(setPage)
        .catch((err) => setError(err.message))
    }, 200)
    return () => clearTimeout(timer)
  }, [query, category])

  return (
    <section>
      <div className="heading">
        <div>
          <p className="eyebrow">Addis Ababa</p>
          <h1>Find a night out</h1>
        </div>
        <div className="filters">
          <input placeholder="Search titles" value={query} onChange={(e) => setQuery(e.target.value)} />
          <select value={category} onChange={(e) => setCategory(e.target.value)}>
            {categories.map((item) => <option key={item || "all"} value={item}>{item || "All categories"}</option>)}
          </select>
        </div>
      </div>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="grid">
        {(page?.data || []).map((event) => (
          <Link key={event.id} to={`/events/${event.id}`} className="ticket">
            <span className="pill">{event.category}</span>
            <h2>{event.title}</h2>
            <p>{event.venue}</p>
            <p className="muted">{when(event.starts_at)}</p>
            <strong>{event.tickets_remaining} seats left</strong>
          </Link>
        ))}
      </div>
      {page && page.data.length === 0 && <p className="muted">No published events match that search.</p>}
    </section>
  )
}
