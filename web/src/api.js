const TOKEN_KEY = "eventbooking.token"

export function token() {
  return localStorage.getItem(TOKEN_KEY) || ""
}

export function setToken(value) {
  localStorage.setItem(TOKEN_KEY, value)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

export async function api(path, { method = "GET", body, auth = true } = {}) {
  const headers = {}
  if (body !== undefined) headers["Content-Type"] = "application/json"
  if (auth && token()) headers.Authorization = `Bearer ${token()}`
  const response = await fetch(path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const type = response.headers.get("content-type") || ""
  const payload = type.includes("json") ? await response.json() : null
  if (!response.ok) {
    const error = new Error(payload?.error?.message || "The request failed")
    error.status = response.status
    error.code = payload?.error?.code || ""
    throw error
  }
  return payload
}

export async function ticketImage(id) {
  const response = await fetch(`/api/tickets/${id}/qr`, {
    headers: token() ? { Authorization: `Bearer ${token()}` } : {},
  })
  if (!response.ok) {
    throw new Error("The ticket code could not be loaded")
  }
  return URL.createObjectURL(await response.blob())
}
