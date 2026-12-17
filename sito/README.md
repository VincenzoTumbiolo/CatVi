# Sito di CatVi

Sito vetrina dell'agenzia: Vue 3 + TypeScript senza librerie di componenti (solo CSS nostro), file
statici su S3 + CloudFront nell'account AWS vtechstudio, hosting in Pulumi Go.

| Cartella | Contenuto |
| --- | --- |
| `frontend/` | Il sito (Vite, Vue Router, Vitest) |
| `infrastructure/` | Hosting Pulumi: bucket S3 privato, CloudFront, certificato ACM e DNS Route 53 (questi ultimi solo con un dominio) |
| `../.github/workflows/` | `pr-check.yml` (pull request verso `main`) e `deploy.yml` (push su `main`) |
| `../deployConfiguration/sito/` | Env file e guida al primo deploy (fuori da git) |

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
| Colori, font, bottoni, card | `frontend/src/assets/theme.css` |
| Illustrazioni (SVG in palette) | `frontend/src/components/art/` |
| Logo | `frontend/src/components/LogoMark.vue` e `frontend/public/favicon.svg` |
| Immagine di anteprima social, icone | `frontend/public/images/og-image.png`, `frontend/public/icons/`, `frontend/public/favicon.ico` |

Palette (dal piano d'azione, §4): blu ciano `#009CBB`, petrolio `#045C66`, magenta `#9E1F70`, verde
acqua `#008C95`, quasi nero `#161E20`. Per i testi piccoli su fondo chiaro usare quasi nero o
petrolio: ciano e verde acqua non hanno abbastanza contrasto. Bottoni: magenta o petrolio con testo bianco.

Titoli in Bricolage Grotesque, testi in Inter (solo caratteri latini, serviti dal sito).

Il modulo contatti non ha backend: apre il programma di posta con il messaggio pronto
(`frontend/src/contact.ts`). L'indirizzo è provvisoriamente `info@vtechstudio.com`.

## Pubblicazione

Solo dalla pipeline, a ogni push su `main` che tocca `sito/` o `.github/` (i documenti in `doc/` non
pubblicano nulla). Senza dominio il sito risponde su `dxxxx.cloudfront.net`. Preparazione una tantum:
`../deployConfiguration/sito/README.md`.

Nessuna nuova variabile d'ambiente per lo sviluppo locale.
