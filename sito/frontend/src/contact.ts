import { site } from '#site'

export interface ContactRequest {
  name: string
  email: string
  business: string
  needs: string[]
  message: string
}

// The site has no backend: the form opens the visitor's mail program with the message ready.
export function contactMailto(r: ContactRequest): string {
  const lines = [`Nome: ${r.name}`, `Email: ${r.email}`]
  if (r.business) lines.push(`Attività: ${r.business}`)
  if (r.needs.length > 0) lines.push(`Mi interessa: ${r.needs.join(', ')}`)
  lines.push('', r.message)
  const subject = `Richiesta dal sito ${site.name}${r.business ? ` · ${r.business}` : ''}`
  return `mailto:${site.email}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(lines.join('\n'))}`
}
