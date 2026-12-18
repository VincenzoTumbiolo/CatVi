# Sito di CatVi

Sito vetrina dell'agenzia: Vue 3 + TypeScript senza librerie di componenti (solo CSS nostro), file
statici su S3 + CloudFront nell'account AWS vtechstudio, hosting in Pulumi Go.

| Cartella | Contenuto |
| --- | --- |
| `frontend/` | Il sito (Vite, Vue Router, Vitest) |
| `infrastructure/` | Hosting Pulumi: bucket S3 privato, CloudFront, certificato ACM e DNS Route 53 (questi ultimi solo con un dominio) |
| `../.github/workflows/` | `pr-check.yml` (pull request verso `main`) e `deploy.yml` (push su `main`) |
| `~/Documents/Work/Personal/_config/catvi/` | Env file e guida al primo deploy (fuori da git) |

## Comandi

```sh
make install   # dipendenze
make dev       # http://localhost:5173
make lint test build
```

## Dove cambiare le cose

| Cosa | File |
| --- | --- |
| Nome, descrizione, email, zona | `frontend/site.config.ts` |
| Tutti i testi delle pagine (bozze da riscrivere) | `frontend/src/content/site.ts` |
| Titoli e descrizioni delle pagine (Google, anteprime) | `frontend/src/content/pages.ts` |
| Colori, font, bottoni, comparse allo scroll | `frontend/src/assets/theme.css` |
| Animazioni legate a scroll e cursore | `frontend/src/motion.ts` |
| Copertine dei lavori (SVG in palette) | `frontend/src/components/art/WorkCover.vue` |
| Logo | `frontend/src/components/LogoMark.vue` e `frontend/public/favicon.svg` |
| Immagine di anteprima social, icone | `frontend/public/images/og-image.png`, `frontend/public/icons/`, `frontend/public/favicon.ico` |

## Identità visiva

Il colore base è l'**ottanio** `#045C66`: il sito vive su toni di ottanio scuro, alternati a sezioni
chiare. Accenti dalla palette del piano (§4): magenta `#9E1F70`, blu ciano `#009CBB`, verde acqua
`#008C95`, quasi nero `#161E20`. Su fondo ottanio i testi piccoli usano le varianti chiare
(`--cyan-light`, `--magenta-light`); su fondo chiaro quasi nero o ottanio. Bottoni: magenta con testo bianco.

L'idea guida è **racconto + codice**, i due mestieri dell'agenzia:

- tre caratteri: Bricolage Grotesque per i titoli, Instrument Serif corsivo per la voce del racconto,
  JetBrains Mono per la voce del codice; testi in Inter (solo caratteri latini, serviti dal sito);
- il logo sono due cerchi che si sovrappongono (Caterina e Vincenzo, racconto e codice);
- nella home, una lente segue il cursore (su touch si muove da sola) e mostra sotto il titolo il suo
  "progetto" tecnico; più giù i due cerchi si uniscono mentre si scorre la pagina;
- il modulo contatti è una lettera da completare, con i campi dentro la frase.

Tutte le animazioni rispettano l'impostazione di sistema "riduci movimento": con quella attiva il sito
resta fermo e leggibile.

| Sezione | Componente |
| --- | --- |
| Hero con la lente | `HeroLens.vue` |
| Nastri dei servizi | `MarqueeBand.vue` |
| Indice delle aree (home) | `AreaIndex.vue` |
| Racconto + codice (scroll) | `VennSection.vue` |
| Pacchetti, passi, lavori, squadra, invito finale | `PackageGrid.vue`, `StepsLine.vue`, `WorkCase.vue` (caso studio), `TeamSplit.vue`, `CtaBand.vue` |

Il modulo contatti non ha backend: apre il programma di posta con il messaggio pronto
(`frontend/src/contact.ts`). L'indirizzo è provvisoriamente `info@catvi.it`: **la casella non esiste ancora**, va creata (o cambiata in `frontend/site.config.ts`) prima di pubblicare il sito.

## Pubblicazione

Solo dalla pipeline, a ogni push su `main` che tocca `sito/` o `.github/` (i documenti in `doc/` non
pubblicano nulla). Per ora il sito risponde su `https://catvi.vtechstudio.com` (sottodominio con zona
Route 53 propria, delegata dallo stack con `parent_zone_id`); senza dominio userebbe `dxxxx.cloudfront.net`. Preparazione una tantum:
`~/Documents/Work/Personal/_config/catvi/README.md`.

Nessuna nuova variabile d'ambiente per lo sviluppo locale.
