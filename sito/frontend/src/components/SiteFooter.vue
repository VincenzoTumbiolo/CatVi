<script setup lang="ts">
import { site } from '#site'
import { footer } from '@/content/site'

const year = new Date().getFullYear()
</script>

<template>
  <footer class="footer">
    <div class="wrap grid">
      <div class="about">
        <p class="tagline">
          <span class="serif">{{ footer.story }}</span> e
          <span class="mono">{{ footer.code }}</span>
        </p>
        <p class="area">{{ site.area }}</p>
      </div>
      <nav aria-label="Pagine">
        <h2>Pagine</h2>
        <RouterLink to="/servizi">Servizi</RouterLink>
        <RouterLink to="/lavori">Lavori</RouterLink>
        <RouterLink to="/chi-siamo">Chi siamo</RouterLink>
        <RouterLink to="/contatti">Contatti</RouterLink>
      </nav>
      <div>
        <h2>Scrivici</h2>
        <a :href="`mailto:${site.email}`">{{ site.email }}</a>
        <a v-for="s in site.social" :key="s.url" :href="s.url" rel="noopener" target="_blank">
          {{ s.label }}
        </a>
      </div>
    </div>
    <div class="wrap">
      <div class="legal">
        <span>© {{ year }} {{ site.name }}</span>
        <RouterLink to="/privacy">Privacy</RouterLink>
      </div>
    </div>
    <div class="giant" aria-hidden="true">
      <span>{{ site.name }}</span>
    </div>
  </footer>
</template>

<style scoped>
.footer {
  position: relative;
  padding-top: clamp(64px, 9vw, 120px);
  background: var(--ottanio-950);
  color: var(--on-dark);
  font-size: 0.95rem;
  overflow: hidden;
}

.grid {
  display: grid;
  grid-template-columns: 2fr 1fr 1fr;
  gap: 40px;
  padding-bottom: 56px;
}

.grid > * {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tagline {
  max-width: 14ch;
  color: #fff;
  font: 700 clamp(1.8rem, 3.4vw, 2.6rem)/1.05 var(--font-heading);
  letter-spacing: -0.03em;
}

.tagline .serif {
  color: var(--magenta-light);
}

.tagline .mono {
  color: var(--cyan-light);
  font-size: 0.86em;
}

.area {
  margin-top: 12px;
}

h2 {
  margin-bottom: 6px;
  color: var(--cyan-light);
  font: 500 0.75rem/1 var(--font-mono);
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

a {
  width: fit-content;
  color: #fff;
  text-decoration: none;
  background: linear-gradient(currentColor, currentColor) 0 100% / 0 1px no-repeat;
  transition: background-size 0.4s var(--ease-out);
  overflow-wrap: anywhere;
}

a:hover {
  background-size: 100% 1px;
}

.legal {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding-block: 20px;
  border-top: 1px solid var(--line-dark);
  font: 400 0.8rem/1.4 var(--font-mono);
}

.giant {
  display: flex;
  justify-content: center;
  margin-top: 8px;
  margin-bottom: -0.2em;
  font: 800 clamp(6rem, 29vw, 26rem)/0.8 var(--font-heading);
  letter-spacing: -0.07em;
  user-select: none;
}

.giant span {
  background: linear-gradient(
      100deg,
      var(--ottanio-800) 30%,
      var(--ottanio) 45%,
      var(--teal) 50%,
      var(--ottanio) 55%,
      var(--ottanio-800) 70%
    )
    0 0 / 300% 100%;
  background-clip: text;
  color: transparent;
  transition: background-position 1.6s var(--ease-out);
}

.footer:hover .giant span {
  background-position: 100% 0;
}

@media (max-width: 760px) {
  .grid {
    grid-template-columns: 1fr 1fr;
  }

  .about {
    grid-column: 1 / -1;
  }
}
</style>
