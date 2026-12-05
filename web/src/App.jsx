import { Navigate, NavLink, Route, Routes } from "react-router-dom"
import { homeFor, useAuth } from "./auth"
import { AccountPage } from "./pages/AccountPage"
import { AdminPage } from "./pages/AdminPage"
import { AuthPage } from "./pages/AuthPage"
import { EventPage } from "./pages/EventPage"
import { EventsPage } from "./pages/EventsPage"
import { OrganizerPage } from "./pages/OrganizerPage"
import { SellPage } from "./pages/SellPage"
import { ScanPage } from "./pages/ScanPage"
import { TicketsPage } from "./pages/TicketsPage"

const links = [
  { to: "/events", label: "Events", roles: [undefined, "attendee", "admin", "organizer"] },
  { to: "/tickets", label: "Tickets", roles: ["attendee"] },
  { to: "/organize", label: "Organize", roles: ["organizer"] },
  { to: "/sell", label: "Sell", roles: ["pos"] },
  { to: "/scan", label: "Check in", roles: ["scanner"] },
  { to: "/admin", label: "Admin", roles: ["admin"] },
]

export function App() {
  const { user, ready, logout } = useAuth()
  return (
    <div className="app">
      <header className="top">
        <NavLink to="/events" className="brand">EventBooking</NavLink>
        <nav>
          {links.filter((link) => link.roles.includes(user?.role)).map((link) => (
            <NavLink key={link.to} to={link.to}>{link.label}</NavLink>
          ))}
        </nav>
        <div className="account">
          {user ? (
            <>
              <NavLink to="/account">{user.full_name}</NavLink>
              <button type="button" className="ghost" onClick={logout}>Log out</button>
            </>
          ) : (
            <NavLink to="/login">Log in</NavLink>
          )}
        </div>
      </header>
      <main>
        {!ready ? <p className="muted">Loading…</p> : (
          <Routes>
            <Route path="/" element={<Navigate to={user ? homeFor(user) : "/events"} replace />} />
            <Route path="/login" element={<AuthPage mode="login" />} />
            <Route path="/register" element={<AuthPage mode="register" />} />
            <Route path="/account" element={<Guard><AccountPage /></Guard>} />
            <Route path="/events" element={<EventsPage />} />
            <Route path="/events/:id" element={<EventPage />} />
            <Route path="/tickets" element={<Guard role="attendee"><TicketsPage /></Guard>} />
            <Route path="/organize" element={<Guard role="organizer"><OrganizerPage /></Guard>} />
            <Route path="/sell" element={<Guard role="pos"><SellPage /></Guard>} />
            <Route path="/scan" element={<Guard role="scanner"><ScanPage /></Guard>} />
            <Route path="/admin" element={<Guard role="admin"><AdminPage /></Guard>} />
            <Route path="*" element={<Navigate to="/events" replace />} />
          </Routes>
        )}
      </main>
    </div>
  )
}

function Guard({ role, children }) {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  if (role && user.role !== role) return <Navigate to={homeFor(user)} replace />
  return children
}
