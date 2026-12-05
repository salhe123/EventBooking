export function percentFromBps(bps) {
  const points = Number(bps) || 0
  const whole = Math.trunc(points / 100)
  const frac = String(Math.abs(points % 100)).padStart(2, "0")
  return `${whole}.${frac}%`
}

export function etb(cents) {
  const amount = BigInt(cents || 0)
  const sign = amount < 0n ? "-" : ""
  const abs = amount < 0n ? -amount : amount
  const whole = (abs / 100n).toString()
  const frac = (abs % 100n).toString().padStart(2, "0")
  return `${sign}ETB ${whole}.${frac}`
}

export function centsToBirr(cents) {
  const amount = BigInt(cents || 0)
  const sign = amount < 0n ? "-" : ""
  const abs = amount < 0n ? -amount : amount
  return `${sign}${abs / 100n}.${(abs % 100n).toString().padStart(2, "0")}`
}

export function birrToCents(text) {
  const match = /^(\d+)(?:\.(\d{1,2}))?$/.exec(String(text).trim())
  if (!match) return null
  const cents = BigInt(match[1]) * 100n + BigInt((match[2] || "").padEnd(2, "0"))
  if (cents > BigInt(Number.MAX_SAFE_INTEGER)) return null
  return Number(cents)
}

export function when(value) {
  if (!value) return ""
  return new Date(value).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" })
}

export function localInput(value) {
  const date = value instanceof Date ? value : new Date(value)
  if (Number.isNaN(date.getTime())) return ""
  const pad = (part) => String(part).padStart(2, "0")
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function rfc3339(localValue) {
  if (!localValue) return ""
  const date = new Date(localValue)
  if (Number.isNaN(date.getTime())) return ""
  return date.toISOString()
}

export function tomorrowEvening() {
  const start = new Date()
  start.setDate(start.getDate() + 1)
  start.setHours(19, 0, 0, 0)
  const end = new Date(start)
  end.setHours(22, 0, 0, 0)
  const saleStart = new Date()
  saleStart.setMinutes(0, 0, 0)
  return {
    starts_at: localInput(start),
    ends_at: localInput(end),
    sale_starts_at: localInput(saleStart),
    sale_ends_at: localInput(start),
  }
}
