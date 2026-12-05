import { useEffect, useState } from "react"
import { Link, useNavigate } from "react-router-dom"
import { api } from "../api"
import { etb, when } from "../format"
import { coverFor } from "../posters"

const doors = [
  { category: "concert", title: "Concerts", copy: "Rooms, stages, and late sets", picture: "/posters/stage.jpg" },
  { category: "conference", title: "Talks", copy: "Halls and one-night ideas", picture: "/posters/conference.jpg" },
  { category: "workshop", title: "Workshops", copy: "Small groups, hands on", picture: "/posters/workshop.jpg" },
  { category: "sports", title: "Sports", copy: "Match day, counted seats", picture: "/posters/sports.jpg" },
]

const steps = [
  ["Pick a night", "Browse what is on sale in Addis Ababa and choose how many seats you want."],
  ["Pay the ticket price", "The amount you pay is the price on the ticket. Fees come out of the organizer’s side."],
  ["Walk in with a QR", "Each seat gets a ticket number and a code the gate can scan once."],
]

export function LandingPage() {
  const navigate = useNavigate()
  const [events, setEvents] = useState([])
  const [fromCents, setFromCents] = useState(null)

  useEffect(() => {
    let live = true
    api("/api/events", { auth: false })
      .then(async (page) => {
        const rows = page.data || []
        if (!live) return
        setEvents(rows)
        const lead = rows[0]
        if (!lead) return
        const types = await api(`/api/events/${lead.id}/ticket-types`, { auth: false })
        const prices = (types.data || []).map((ticket) => ticket.price_cents).filter((price) => price > 0)
        if (live && prices.length) setFromCents(Math.min(...prices))
      })
      .catch(() => {
        if (live) setEvents([])
      })
    return () => {
      live = false
    }
  }, [])

  const lead = events[0]

  function search(event) {
    event.preventDefault()
    const query = new FormData(event.target).get("q")
    navigate(query ? `/events?q=${encodeURIComponent(String(query))}` : "/events")
  }

  return (
    <div className="landing">
      <section className="hero">
        <img src={lead ? coverFor(lead) : "/posters/stage.jpg"} alt="" />
        <div className="hero-shade" />
        <div className="hero-copy">
          <p className="eyebrow">Addis Ababa</p>
          <h1>{lead ? lead.title : "Nights worth leaving the house for"}</h1>
          <p>
            {lead
              ? `${lead.venue} · ${when(lead.starts_at)} · ${lead.tickets_remaining} seats left`
              : "Concerts, talks, workshops, and match days. Tickets in birr."}
          </p>
          <div className="actions">
            <Link className="solid" to={lead ? `/events/${lead.id}` : "/events"}>
              {fromCents ? `Tickets from ${etb(fromCents)}` : "Get tickets"}
            </Link>
            <Link className="ghost" to="/events">See what is on</Link>
          </div>
          <form className="hero-search" onSubmit={search}>
            <input name="q" placeholder="Search a title or a room" aria-label="Search events" />
            <button type="submit">Search</button>
          </form>
        </div>
      </section>

      <div className="landing-wrap">
        <div className="doors">
          {doors.map((door) => (
            <Link key={door.category} to={`/events?category=${door.category}`} className="door">
              <img src={door.picture} alt="" />
              <span>
                <strong>{door.title}</strong>
                <em>{door.copy}</em>
              </span>
            </Link>
          ))}
        </div>

        {lead && (
          <Link to={`/events/${lead.id}`} className="feature">
            <img src={coverFor(lead)} alt="" />
            <div>
              <p className="eyebrow">On sale now</p>
              <h2>{lead.title}</h2>
              <p>{lead.description}</p>
              <p className="muted">{lead.venue} · {when(lead.starts_at)}</p>
              <strong>{fromCents ? `From ${etb(fromCents)}` : `${lead.tickets_remaining} seats left`}</strong>
            </div>
          </Link>
        )}

        <section className="steps">
          {steps.map(([title, copy], index) => (
            <article key={title}>
              <span>{index + 1}</span>
              <h2>{title}</h2>
              <p className="muted">{copy}</p>
            </article>
          ))}
        </section>

        <section className="host">
          <div>
            <p className="eyebrow">Organizers</p>
            <h2>Put a show on sale</h2>
            <p className="muted">Create the event, set the seats, and take payment at the door or online. An administrator approves a new organizer before the first sale.</p>
          </div>
          <Link className="solid" to="/register">Start as an organizer</Link>
        </section>
      </div>
    </div>
  )
}
