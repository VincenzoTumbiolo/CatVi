<script setup lang="ts">
import { site } from '#site'
import LogoMark from './LogoMark.vue'

const year = new Date().getFullYear()
</script>

<template>
  <footer class="footer">
    <div class="wrap grid">
      <div class="about">
        <RouterLink to="/" class="brand">
          <LogoMark class="mark" />
          <span>{{ site.name }}</span>
        </RouterLink>
        <p>{{ site.tagline }}.<br />{{ site.area }}.</p>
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
    <div class="wrap legal">
      <span>© {{ year }} {{ site.name }}</span>
      <RouterLink to="/privacy">Privacy</RouterLink>
    </div>
  </footer>
</template>

<style scoped>
.footer {
  padding-top: 64px;
  background: var(--ink);
  color: rgb(255 255 255 / 75%);
  font-size: 0.95rem;
}

.grid {
  display: grid;
  grid-template-columns: 2fr 1fr 1fr;
  gap: 40px;
  padding-bottom: 48px;
}

.grid > * {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  color: #fff;
  font: 800 1.5rem/1 var(--font-heading);
  text-decoration: none;
}

.mark {
  width: 30px;
  height: 30px;
}

h2 {
  color: #fff;
  font: 600 0.8rem/1 var(--font-body);
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

a {
  color: rgb(255 255 255 / 85%);
  text-decoration: none;
  width: fit-content;
}

a:hover {
  color: #fff;
  text-decoration: underline;
}

.legal {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding-block: 20px;
  border-top: 1px solid rgb(255 255 255 / 12%);
  font-size: 0.85rem;
}

@media (max-width: 760px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
