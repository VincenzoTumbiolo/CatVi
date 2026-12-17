// Public pages: router meta, document title and description, sitemap.xml.
export interface Page {
  path: string
  name: string
  title: string
  description: string
}

export const pages: Page[] = [
  {
    path: '/',
    name: 'home',
    title: 'CatVi · Comunicazione e innovazione digitale',
    description:
      'Contenuti, foto e video che raccontano la tua attività, e siti, app e automazioni che la fanno crescere.',
  },
  {
    path: '/servizi',
    name: 'servizi',
    title: 'Servizi · CatVi',
    description:
      'Comunicazione e contenuti, digitale e tecnologia, pacchetti integrati: tutto quello che facciamo.',
  },
  {
    path: '/lavori',
    name: 'lavori',
    title: 'Lavori · CatVi',
    description: 'Progetti realizzati: piattaforme, siti, portali, contenuti foto e video.',
  },
  {
    path: '/chi-siamo',
    name: 'chi-siamo',
    title: 'Chi siamo · CatVi',
    description: 'Caterina e Vincenzo: chi racconta e chi costruisce, nella stessa squadra.',
  },
  {
    path: '/contatti',
    name: 'contatti',
    title: 'Contatti · CatVi',
    description: 'Raccontaci di cosa hai bisogno: ti rispondiamo entro due giorni lavorativi.',
  },
  {
    path: '/privacy',
    name: 'privacy',
    title: 'Privacy · CatVi',
    description: 'Come trattiamo i dati di chi visita il sito e ci scrive.',
  },
]

export function pageByName(name: string): Page {
  const page = pages.find((p) => p.name === name)
  if (!page) throw new Error(`unknown page ${name}`)
  return page
}
