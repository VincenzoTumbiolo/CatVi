<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { site } from '#site'
import LogoMark from './LogoMark.vue'

const links = [
  { to: '/servizi', label: 'Servizi' },
  { to: '/lavori', label: 'Lavori' },
  { to: '/chi-siamo', label: 'Chi siamo' },
]

const open = ref(false)
const hidden = ref(false)
const scrolled = ref(false)
const route = useRoute()

watch(
  () => route.fullPath,
  () => (open.value = false),
)
watch(open, (v) => document.documentElement.classList.toggle('menu-open', v))

let last = 0
function onScroll() {
  const y = window.scrollY
  scrolled.value = y > 24
  hidden.value = y > 160 && y > last && !open.value
  last = y
}

onMounted(() => window.addEventListener('scroll', onScroll, { passive: true }))
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>

<template>
  <header class="header" :class="{ open, hidden, scrolled }">
    <div class="wrap">
      <div class="bar">
        <RouterLink to="/" class="brand" :aria-label="`${site.name}, home`">
          <LogoMark class="mark" />
          <span>{{ site.name }}</span>
        </RouterLink>
        <nav class="nav" aria-label="Principale">
          <RouterLink v-for="l in links" :key="l.to" :to="l.to" class="link">
            <span>{{ l.label }}</span>
          </RouterLink>
        </nav>
        <RouterLink to="/contatti" class="btn btn-primary cta">
          Parliamone <span class="arrow" aria-hidden="true">→</span>
        </RouterLink>
        <button
          class="toggle"
          type="button"
          :aria-expanded="open"
          aria-controls="mobile-nav"
          @click="open = !open"
        >
          <span class="sr-only">{{ open ? 'Chiudi il menu' : 'Apri il menu' }}</span>
          <span class="lines" aria-hidden="true"></span>
        </button>
      </div>
    </div>
    <nav id="mobile-nav" class="sheet" aria-label="Menu" :inert="!open">
      <div class="wrap sheet-inner">
        <RouterLink
          v-for="(l, i) in [...links, { to: '/contatti', label: 'Contatti' }]"
          :key="l.to"
          :to="l.to"
          class="sheet-link"
          :style="{ '--d': i }"
        >
          <span class="mono">0{{ i + 1 }}</span
          >{{ l.label }}
        </RouterLink>
        <a :href="`mailto:${site.email}`" class="sheet-mail">{{ site.email }}</a>
      </div>
    </nav>
  </header>
</template>

<style scoped>
.header {
  position: fixed;
  inset: 0 0 auto;
  z-index: 30;
  padding-top: 14px;
  transition: transform 0.5s var(--ease-out);
}

.header.hidden:not(:focus-within) {
  transform: translateY(-120%);
}

.bar {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 24px;
  min-height: 64px;
  padding: 8px 8px 8px 22px;
  border: 1px solid transparent;
  border-radius: var(--pill);
  transition:
    background-color 0.4s var(--ease),
    border-color 0.4s var(--ease);
}

.scrolled .bar,
.open .bar {
  border-color: var(--line-dark);
  background: color-mix(in srgb, var(--ottanio-900) 72%, transparent);
  backdrop-filter: blur(18px) saturate(1.4);
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: #fff;
  font: 800 1.4rem/1 var(--font-heading);
  letter-spacing: -0.04em;
  text-decoration: none;
}

.mark {
  width: 40px;
  height: 27px;
  transition: transform 0.6s var(--ease-out);
}

.brand:hover .mark {
  transform: rotate(-12deg) scale(1.08);
}

.nav {
  display: flex;
  gap: 4px;
  margin-inline: auto;
}

.link {
  position: relative;
  padding: 10px 16px;
  color: var(--on-dark);
  font-weight: 500;
  text-decoration: none;
  transition: color 0.3s var(--ease);
}

.link::after {
  content: '';
  position: absolute;
  left: 50%;
  bottom: 4px;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--magenta-light);
  transform: translateX(-50%) scale(0);
  transition: transform 0.4s var(--ease-out);
}

.link:hover,
.link.router-link-active {
  color: #fff;
}

.link:hover::after,
.link.router-link-active::after {
  transform: translateX(-50%) scale(1);
}

.cta {
  min-height: 48px;
  padding: 10px 22px;
}

.toggle {
  display: none;
}

.sheet {
  display: none;
}

@media (max-width: 820px) {
  .nav,
  .cta {
    display: none;
  }

  .bar {
    justify-content: space-between;
    padding-left: 18px;
  }

  .toggle {
    display: grid;
    place-items: center;
    width: 48px;
    height: 48px;
    border: 1px solid var(--line-dark);
    border-radius: 50%;
    background: transparent;
    color: #fff;
    cursor: pointer;
  }

  .lines,
  .lines::before,
  .lines::after {
    display: block;
    width: 18px;
    height: 1.5px;
    border-radius: 2px;
    background: currentColor;
    transition: transform 0.4s var(--ease-out);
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
    top: -5px;
  }

  .lines::after {
    top: 5px;
  }

  .open .lines {
    background: transparent;
  }

  .open .lines::before {
    transform: translateY(5px) rotate(45deg);
  }

  .open .lines::after {
    transform: translateY(-5px) rotate(-45deg);
  }

  .sheet {
    position: fixed;
    inset: 0;
    z-index: 1;
    display: flex;
    background: var(--ottanio-950);
    clip-path: circle(0 at calc(100% - 44px) 46px);
    visibility: hidden;
    transition:
      clip-path 0.7s var(--ease-out),
      visibility 0s 0.7s;
  }

  .open .sheet {
    clip-path: circle(150% at calc(100% - 44px) 46px);
    visibility: visible;
    transition: clip-path 0.8s var(--ease-out);
  }

  .sheet-inner {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 4px;
    padding-top: 100px;
    padding-bottom: 40px;
  }

  .sheet-link {
    display: flex;
    align-items: baseline;
    gap: 16px;
    padding-block: 10px;
    color: #fff;
    font: 700 clamp(2.4rem, 11vw, 3.6rem)/1.05 var(--font-heading);
    letter-spacing: -0.04em;
    text-decoration: none;
    opacity: 0;
    transform: translateY(30px);
    transition:
      opacity 0.5s var(--ease),
      transform 0.7s var(--ease-out);
  }

  .open .sheet-link {
    opacity: 1;
    transform: none;
    transition-delay: calc(var(--d) * 70ms + 200ms);
  }

  .sheet-link .mono {
    color: var(--cyan-light);
    font-size: 0.9rem;
  }

  .sheet-link.router-link-active {
    color: var(--magenta-light);
  }

  .sheet-mail {
    margin-top: 32px;
    color: var(--on-dark);
    font-family: var(--font-mono);
    font-size: 0.95rem;
    overflow-wrap: anywhere;
  }
}
</style>
