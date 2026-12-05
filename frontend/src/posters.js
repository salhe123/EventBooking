const covers = {
  concert: ["/posters/stage.jpg", "/posters/crowd.jpg", "/posters/concert.jpg", "/posters/night.jpg"],
  conference: ["/posters/conference.jpg"],
  workshop: ["/posters/workshop.jpg"],
  sports: ["/posters/sports.jpg"],
  other: ["/posters/night.jpg", "/posters/crowd.jpg"],
}

export function coverFor(event) {
  const list = covers[event?.category] || covers.other
  const seed = String(event?.id || event?.title || "")
  const index = [...seed].reduce((sum, char) => sum + char.charCodeAt(0), 0) % list.length
  return list[index]
}
