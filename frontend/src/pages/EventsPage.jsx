import { useEffect, useState } from "react"
import { Link, useSearchParams } from "react-router-dom"
import { api } from "../api"
import { when } from "../format"
import { coverFor } from "../posters"

const categories = ["", "concert", "conference", "workshop", "sports", "other"]

export function EventsPage() {
  const [params, setParams] = useSearchParams()
  const query = params.get("q") || ""
  const category = params.get("category") || ""
  const [page, setPage] = useState(null)
  const [error, setError] = useState("")

  function update(next) {
    const following = new URLSearchParams()
    if (next.q) following.set("q", next.q)
    if (next.category) following.set("category", next.category)
    setParams(following, { replace: true })
  }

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
          <input placeholder="Search titles" value={query} onChange={(e) => update({ q: e.target.value, category })} />
          <select value={category} onChange={(e) => update({ q: query, category: e.target.value })}>
            {categories.map((item) => <option key={item || "all"} value={item}>{item || "All categories"}</option>)}
          </select>
        </div>
      </div>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="grid">
        {(page?.data || []).map((event) => (
          <Link key={event.id} to={`/events/${event.id}`} className="show">
            <img src={coverFor(event)} alt="" />
            <div className="show-body">
              <span className="pill">{event.category}</span>
              <h2>{event.title}</h2>
              <p>{event.venue}</p>
              <p className="muted">{when(event.starts_at)}</p>
              <strong>{event.tickets_remaining} seats left</strong>
            </div>
          </Link>
        ))}
      </div>
      {page && page.data.length === 0 && <p className="muted">No published events match that search.</p>}
    </section>
  )
}
