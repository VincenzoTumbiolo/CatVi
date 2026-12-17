import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv, type Plugin } from 'vite'
import { site } from './site.config.ts'
import { pages } from './src/content/pages.ts'
import { robotsTxt, sitemapXml, SITE_URL_TOKEN } from './src/content/seo.ts'

// Fills the %SITE_*% placeholders of index.html from site.config.ts. SITE_URL stays a token until
// the deploy knows the public address.
function siteHtml(siteUrl: string): Plugin {
  const escape = (v: string) =>
    v.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
  const values: Record<string, string> = {
    SITE_NAME: escape(site.name),
    SITE_TITLE: escape(pages[0]?.title ?? site.name),
    SITE_DESCRIPTION: escape(site.description),
    SITE_URL: siteUrl,
  }
  return {
    name: 'site-html',
    transformIndexHtml: {
      order: 'pre',
      handler: (html) => html.replace(/%(SITE_[A-Z_]+)%/g, (m, key: string) => values[key] ?? m),
    },
  }
}

function seoFiles(siteUrl: string): Plugin {
  return {
    name: 'site-seo-files',
    apply: 'build',
    generateBundle() {
      const today = new Date().toISOString().slice(0, 10)
      const paths = pages.map((p) => p.path)
      this.emitFile({ type: 'asset', fileName: 'robots.txt', source: robotsTxt(siteUrl) })
      this.emitFile({
        type: 'asset',
        fileName: 'sitemap.xml',
        source: sitemapXml(siteUrl, paths, today),
      })
    },
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const siteUrl = (env.SITE_URL || SITE_URL_TOKEN).replace(/\/$/, '')
  return {
    plugins: [vue(), siteHtml(siteUrl), seoFiles(siteUrl)],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '#site': fileURLToPath(new URL('./site.config.ts', import.meta.url)),
      },
    },
  }
})
