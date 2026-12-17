<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { site } from '#site'
import LogoMark from './LogoMark.vue'

const links = [
  { to: '/servizi', label: 'Servizi' },
  { to: '/lavori', label: 'Lavori' },
  { to: '/chi-siamo', label: 'Chi siamo' },
]

const open = ref(false)
const route = useRoute()
watch(
  () => route.fullPath,
  () => (open.value = false),
)
</script>

<template>
  <header class="header" :class="{ open }">
    <div class="wrap bar">
      <RouterLink to="/" class="brand" :aria-label="`${site.name}, home`">
        <LogoMark class="mark" />
        <span>{{ site.name }}</span>
      </RouterLink>
      <button
        class="toggle"
        type="button"
        :aria-expanded="open"
        aria-controls="main-nav"
        @click="open = !open"
      >
        <span class="sr-only">{{ open ? 'Chiudi il menu' : 'Apri il menu' }}</span>
        <span class="lines" aria-hidden="true"></span>
      </button>
      <nav id="main-nav" class="nav" aria-label="Principale">
        <RouterLink v-for="l in links" :key="l.to" :to="l.to" class="link">{{
          l.label
        }}</RouterLink>
        <RouterLink to="/contatti" class="btn btn-primary cta">Parliamone</RouterLink>
      </nav>
    </div>
  </header>
</template>

<style scoped>
.header {
  position: sticky;
  top: 0;
  z-index: 10;
  background: color-mix(in srgb, var(--paper) 88%, transparent);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--line);
}

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 72px;
  gap: 24px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  color: var(--ink);
  font: 800 1.5rem/1 var(--font-heading);
  letter-spacing: -0.03em;
  text-decoration: none;
}

.mark {
  width: 34px;
  height: 34px;
}

.nav {
  display: flex;
  align-items: center;
  gap: 8px;
}

.link {
  padding: 10px 14px;
  border-radius: var(--pill);
  color: var(--ink);
  font-weight: 500;
  text-decoration: none;
}

.link:hover {
  background: var(--cyan-soft);
  color: var(--petrol);
}

.link.router-link-active {
  color: var(--magenta);
}

.cta {
  min-height: 44px;
  margin-left: 8px;
  padding: 10px 22px;
}

.toggle {
  display: none;
}

@media (max-width: 760px) {
  .toggle {
    display: grid;
    place-items: center;
    width: 48px;
    height: 48px;
    border: 0;
    border-radius: var(--pill);
    background: var(--surface);
    color: var(--ink);
    cursor: pointer;
  }

  .lines,
  .lines::before,
  .lines::after {
    display: block;
    width: 20px;
    height: 2px;
    border-radius: 2px;
    background: currentColor;
    transition: transform 0.2s var(--ease);
  }

  .lines {
    position: relative;
  }

  .lines::before,
  .lines::after {
    content: '';
    position: absolute;
    left: 0;
  }

  .lines::before {
    top: -6px;
  }

  .lines::after {
    top: 6px;
  }

  .open .lines {
    background: transparent;
  }

  .open .lines::before {
    transform: translateY(6px) rotate(45deg);
  }

  .open .lines::after {
    transform: translateY(-6px) rotate(-45deg);
  }

  .nav {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    display: none;
    flex-direction: column;
    align-items: stretch;
    padding: 12px var(--gutter) 24px;
    background: var(--paper);
    border-bottom: 1px solid var(--line);
  }

  .open .nav {
    display: flex;
  }

  .link {
    padding: 14px 4px;
    border-radius: 0;
    border-bottom: 1px solid var(--line);
    font-size: 1.15rem;
  }

  .cta {
    margin: 16px 0 0;
  }
}
</style>
