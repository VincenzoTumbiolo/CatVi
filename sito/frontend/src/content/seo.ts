// The public address is known only after the deploy: the build writes this token and the pipeline
// replaces it in index.html, robots.txt and sitemap.xml.
export const SITE_URL_TOKEN = '__SITE_URL__'

export function robotsTxt(siteUrl: string): string {
  return `User-agent: *\nAllow: /\n\nSitemap: ${siteUrl}/sitemap.xml\n`
}

export function sitemapXml(siteUrl: string, paths: string[], lastmod: string): string {
  const urls = paths
    .map((p) => `  <url><loc>${siteUrl}${p}</loc><lastmod>${lastmod}</lastmod></url>`)
    .join('\n')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`
}
