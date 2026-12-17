import { describe, expect, it } from 'vitest'
import { pages } from '@/content/pages'
import { robotsTxt, sitemapXml } from '@/content/seo'
import { routes } from '@/router'

describe('pages', () => {
  it('every page has a route, a title and a description', () => {
    for (const p of pages) {
      const route = routes.find((r) => r.name === p.name)
      expect(route?.path).toBe(p.path)
      expect(p.title.length).toBeGreaterThan(0)
      expect(p.description.length).toBeLessThanOrEqual(160)
    }
    expect(new Set(pages.map((p) => p.path)).size).toBe(pages.length)
  })

  it('robots.txt and sitemap.xml point to the public address', () => {
    expect(robotsTxt('https://catvi.it')).toContain('Sitemap: https://catvi.it/sitemap.xml')
    const xml = sitemapXml('https://catvi.it', ['/', '/servizi'], '2026-12-17')
    expect(xml).toContain('<loc>https://catvi.it/</loc>')
    expect(xml).toContain('<loc>https://catvi.it/servizi</loc>')
  })
})
