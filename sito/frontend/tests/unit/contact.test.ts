import { describe, expect, it } from 'vitest'
import { site } from '#site'
import { contactMailto } from '@/contact'

describe('contactMailto', () => {
  it('addresses the agency with subject and body ready', () => {
    const url = contactMailto({
      name: 'Anna Rossi',
      email: 'anna@example.com',
      business: 'Forno Rossi',
      needs: ['Foto e video', 'Sito o e-commerce'],
      message: 'Vorrei un sito & due video.',
    })
    expect(url.startsWith(`mailto:${site.email}?subject=`)).toBe(true)
    const params = new URLSearchParams(url.split('?')[1])
    expect(params.get('subject')).toBe(`Richiesta dal sito ${site.name} · Forno Rossi`)
    expect(params.get('body')).toBe(
      'Nome: Anna Rossi\nEmail: anna@example.com\nAttività: Forno Rossi\nMi interessa: Foto e video, Sito o e-commerce\n\nVorrei un sito & due video.',
    )
  })

  it('leaves out the optional fields', () => {
    const params = new URLSearchParams(
      contactMailto({ name: 'A', email: 'a@b.it', business: '', needs: [], message: 'Ciao' }).split(
        '?',
      )[1],
    )
    expect(params.get('subject')).toBe(`Richiesta dal sito ${site.name}`)
    expect(params.get('body')).toBe('Nome: A\nEmail: a@b.it\n\nCiao')
  })
})
