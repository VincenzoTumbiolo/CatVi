<script setup lang="ts">
import { ref } from 'vue'
import { contact, cta } from '@/content/site'
import { canHover, reducedMotion, vReveal, vScramble } from '@/motion'

const pull = ref({ x: 0, y: 0 })

function magnet(e: PointerEvent) {
  if (!canHover() || reducedMotion()) return
  const box = (e.currentTarget as HTMLElement).getBoundingClientRect()
  pull.value = {
    x: (e.clientX - box.left - box.width / 2) * 0.35,
    y: (e.clientY - box.top - box.height / 2) * 0.35,
  }
}
</script>

<template>
  <section class="section deep band" aria-labelledby="cta-title">
    <div class="wrap inner">
      <p v-reveal v-scramble class="label">{{ contact.label }}</p>
      <h2 id="cta-title" v-reveal="1">{{ cta.title }}</h2>
      <div class="row">
        <p v-reveal="2" class="lead">{{ cta.text }}</p>
        <div class="zone" @pointermove="magnet" @pointerleave="pull = { x: 0, y: 0 }">
          <RouterLink
            to="/contatti"
            class="orb"
            :style="{ transform: `translate(${pull.x}px, ${pull.y}px)` }"
          >
            <span>{{ cta.button }}</span>
            <span class="arrow" aria-hidden="true">→</span>
          </RouterLink>
        </div>
      </div>
      <p class="giant serif" aria-hidden="true">{{ cta.big }}<span class="mono">.</span></p>
    </div>
  </section>
</template>

<style scoped>
.band {
  overflow: hidden;
  padding-bottom: 0;
}

.inner {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 28px;
}

h2 {
  max-width: 20ch;
  font-size: clamp(2rem, 4.4vw, 3.8rem);
}

.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
}

.zone {
  display: grid;
  place-items: center;
  width: 260px;
  height: 260px;
  margin: -40px;
}

.orb {
  position: relative;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 4px;
  width: 180px;
  height: 180px;
  border-radius: 50%;
  background: var(--magenta);
  color: #fff;
  font: 600 1.1rem/1.2 var(--font-body);
  text-decoration: none;
  overflow: hidden;
  isolation: isolate;
  transition:
    transform 0.5s var(--ease-out),
    color 0.4s var(--ease);
}

.orb::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  border-radius: 50%;
  background: #fff;
  transform: scale(0);
  transition: transform 0.6s var(--ease-out);
}

.orb:hover {
  color: var(--magenta);
}

.orb:hover::before {
  transform: scale(1);
}

.orb .arrow {
  font-size: 1.4rem;
  transition: transform 0.5s var(--ease-out);
}

.orb:hover .arrow {
  transform: translateX(6px) rotate(-45deg);
}

.giant {
  margin: clamp(24px, 4vw, 48px) 0 -0.22em;
  color: transparent;
  font-size: clamp(4rem, 17.5vw, 17rem);
  line-height: 1;
  white-space: nowrap;
  -webkit-text-stroke: 1.5px color-mix(in srgb, var(--cyan-light) 45%, transparent);
  background: linear-gradient(90deg, var(--magenta-light), var(--cyan-light)) 0 0 / 0% 100%
    no-repeat;
  background-clip: text;
  transition: background-size 1.4s var(--ease-out);
}

.band:hover .giant {
  background-size: 100% 100%;
}

.giant .mono {
  font-size: 0.8em;
}

@media (max-width: 600px) {
  .zone {
    width: auto;
    height: auto;
    margin: 0;
  }

  .orb {
    width: 150px;
    height: 150px;
  }
}
</style>
