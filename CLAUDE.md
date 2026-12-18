# CLAUDE.md

CatVi (working name): communication and digital innovation agency of Caterina Mezzapelle and
Vincenzo Tumbiolo. Business docs in Italian in `doc/` (start from `doc/PIANO_AZIONE.md`); the
agency website in `sito/`.

- `sito/frontend`: Vue 3 + TS + Vue Router, no UI library (owner's choice: full freedom on the
  look). Identity in `site.config.ts`, every text in `src/content/site.ts`, page meta in
  `src/content/pages.ts`, palette and base styles in `src/assets/theme.css` (use its variables,
  never hard-code colors outside SVG art), motion helpers (`v-reveal`, `v-scramble`,
  `useScrollProgress`) in `src/motion.ts`. Base colour is ottanio (`--ottanio*`); the design idea is
  "story + code": serif italic (`.serif`) for the story voice, mono (`.mono`) for the code voice.
  Every animation must degrade under `prefers-reduced-motion`. Covers are hand-written SVG.
- `sito/infrastructure`: Pulumi Go mirroring VTechProfessional (`main.go` → `config` → `src` →
  `src/site`): private S3 bucket, CloudFront with SPA routing function and security headers, ACM +
  Route 53 only with `domain_name` (optional `parent_zone_id` writes the NS delegation of a subdomain zone, today catvi.vtechstudio.com). Project `catvi-site`, stack `organization/catvi-site/<SITE_PREFIX>`,
  resources `<SITE_PREFIX>-<suffix>`.
- CI: `.github/workflows/pr-check.yml` (PRs to main) and `deploy.yml` (push to main touching `sito/`
  or `.github/`), settings from the `PROD_ENV_FILE_EU_CENTRAL_1` secret via
  `.github/scripts/load-deploy-config.sh`. Deploy role: the shared `githubDeployRole`. No artifacts.
- Env file and deploy guide live outside the repo in `~/Documents/Work/Personal/_config/catvi/`: never copy them here, never touch env files.

Rules: AWS only with `AWS_PROFILE=vtech`; never deploy or `pulumi up` (preview is fine); work on
`development`, push only when asked, never push `main`; `make -C sito lint test build` green before
committing; Conventional Commits. Code and comments in English, everything people read in Italian.
