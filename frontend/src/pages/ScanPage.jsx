import { useEffect, useRef, useState } from "react"
import { api } from "../api"
import { when } from "../format"

export function ScanPage() {
  const videoRef = useRef(null)
  const streamRef = useRef(null)
  const [token, setToken] = useState("")
  const [result, setResult] = useState(null)
  const [events, setEvents] = useState([])
  const [rows, setRows] = useState([])
  const [error, setError] = useState("")
  const [pending, setPending] = useState(false)
  const [cameraOn, setCameraOn] = useState(false)
  const [cameraNote, setCameraNote] = useState("")

  async function loadAttendance() {
    const page = await api("/api/staff/events")
    const assigned = page.data || []
    setEvents(assigned)
    const lists = await Promise.all(assigned.map((event) => api(`/api/events/${event.id}/attendance`)))
    setRows(lists.flatMap((list, index) => (list.data || []).map((row) => ({ ...row, eventTitle: assigned[index].title }))))
  }

  useEffect(() => {
    loadAttendance().catch((err) => setError(err.message))
    return () => streamRef.current?.getTracks().forEach((track) => track.stop())
  }, [])

  function stopCamera() {
    streamRef.current?.getTracks().forEach((track) => track.stop())
    streamRef.current = null
    setCameraOn(false)
  }

  async function check(identifier) {
    setError("")
    setResult(null)
    setPending(true)
    try {
      setResult(await api("/api/tickets/validate", { method: "POST", body: { token: identifier } }))
      setToken("")
      await loadAttendance()
    } catch (err) {
      setError(err.message)
    } finally {
      setPending(false)
    }
  }

  async function startCamera() {
    setCameraNote("")
    if (!("BarcodeDetector" in window) || !navigator.mediaDevices?.getUserMedia) {
      setCameraNote("This browser cannot read a QR code from the camera. Paste the token instead.")
      return
    }
    try {
      streamRef.current = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } })
      setCameraOn(true)
    } catch {
      setCameraNote("The camera was not available. Paste the token instead.")
    }
  }

  useEffect(() => {
    if (!cameraOn || !videoRef.current || !streamRef.current) return undefined
    const video = videoRef.current
    video.srcObject = streamRef.current
    let live = true
    const detector = new window.BarcodeDetector({ formats: ["qr_code"] })
    video.play().then(async () => {
      while (live) {
        try {
          const codes = await detector.detect(video)
          const value = codes[0]?.rawValue
          if (value) {
            live = false
            stopCamera()
            await check(value)
            return
          }
        } catch {
          // The next frame may not be ready yet.
        }
        await new Promise((resolve) => setTimeout(resolve, 300))
      }
    }).catch(() => setCameraNote("The camera was not available. Paste the token instead."))
    return () => {
      live = false
    }
  }, [cameraOn])

  async function submit(event) {
    event.preventDefault()
    await check(token)
  }

  return (
    <section className="narrow">
      <h1>Check in</h1>
      <div className="actions">
        <button type="button" onClick={cameraOn ? stopCamera : startCamera}>{cameraOn ? "Stop camera" : "Scan with the camera"}</button>
      </div>
      {cameraNote && <p className="notice">{cameraNote}</p>}
      {cameraOn && <video ref={videoRef} className="lens" muted playsInline />}
      <form className="card form" onSubmit={submit}>
        <label>Ticket token or number
          <input value={token} onChange={(e) => setToken(e.target.value)} autoFocus required />
        </label>
        {error && <p className="notice error" role="alert">{error}</p>}
        <button type="submit" disabled={pending}>{pending ? "Checking…" : "Check in"}</button>
      </form>
      {result && (
        <article className={`card ${result.valid ? "ok" : "bad"}`}>
          <h2>{result.valid ? "Welcome in" : "Not admitted"}</h2>
          {result.reason && <p>{result.reason.replaceAll("_", " ")}</p>}
          {result.ticket && (
            <p>{result.ticket.event_title} · {result.ticket.ticket_type} · {result.ticket.ticket_number}<br />{when(result.ticket.starts_at)}</p>
          )}
        </article>
      )}
      <article className="card">
        <h2>Already inside</h2>
        {events.length === 0 && <p className="muted">No events are assigned to this scanner.</p>}
        {rows.map((row) => <p key={row.id}>{row.ticket_number} · {row.eventTitle} · {when(row.checked_in_at)}</p>)}
        {events.length > 0 && rows.length === 0 && <p className="muted">Nobody has checked in yet.</p>}
      </article>
    </section>
  )
}
