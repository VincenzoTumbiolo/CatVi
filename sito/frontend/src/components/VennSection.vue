<script setup lang="ts">
import { computed, ref } from 'vue'
import { site } from '#site'
import { home, why } from '@/content/site'
import { useScrollProgress } from '@/motion'

const root = ref<HTMLElement | null>(null)
const progress = useScrollProgress(root)
// The circles meet in the first 70% of the scroll; the rest leaves time to read.
const meet = computed(() => {
  const t = Math.min(1, progress.value / 0.7)
  return 1 - Math.pow(1 - t, 3)
})
const step = computed(() => Math.min(3, Math.floor(progress.value * 4.2)))
</script>

<template>
  <section ref="root" class="venn deep" :style="{ '--t': meet }" aria-labelledby="why-title">
    <div class="sticky">
      <div class="wrap grid">
        <div class="copy">
          <p class="label">{{ home.why.label }}</p>
          <h2 id="why-title">{{ why.title }}</h2>
          <p class="lead">{{ why.lead }}</p>
          <ol class="points">
            <li v-for="(p, i) in why.points" :key="p.title" :class="{ on: step > i }">
              <span class="mono">0{{ i + 1 }}</span>
              <div>
                <h3>{{ p.title }}</h3>
                <p>{{ p.text }}</p>
              </div>
            </li>
          </ol>
        </div>
        <div class="stage" aria-hidden="true">
          <div class="circle story">
            <span class="serif">{{ home.why.story }}</span>
          </div>
          <div class="circle code">
            <span class="mono">{{ home.why.code }}</span>
          </div>
          <span class="core">{{ site.name }}</span>
          <svg class="orbit" viewBox="0 0 100 100">
            <circle cx="50" cy="50" r="49" />
          </svg>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.venn {
  --t: 0;
  position: relative;
  height: 280vh;
}

.sticky {
  position: sticky;
  top: 0;
  display: flex;
  align-items: center;
  min-height: 100vh;
  padding-block: calc(var(--header) + 16px) 48px;
  overflow: hidden;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  gap: clamp(32px, 6vw, 96px);
}

.copy {
  display: grid;
  gap: 22px;
}

.copy h2 {
  font-size: clamp(2.2rem, 4.6vw, 4rem);
}

.points {
  display: grid;
  gap: 4px;
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
}

.points li {
  display: grid;
  grid-template-columns: 40px 1fr;
  gap: 12px;
  padding-block: 14px;
  border-top: 1px solid var(--line-dark);
  opacity: 0.32;
  transition: opacity 0.6s var(--ease);
}

.points li.on {
  opacity: 1;
}

.points .mono {
  padding-top: 3px;
  color: var(--magenta-light);
  font-size: 0.8rem;
}

.points h3 {
  font-size: 1.2rem;
}

.points p {
  margin-top: 4px;
  color: var(--on-dark);
  font-size: 0.98rem;
}

.stage {
  position: relative;
  aspect-ratio: 1;
  width: 100%;
  max-width: 560px;
  justify-self: center;
}

.circle {
  position: absolute;
  top: 18%;
  width: 64%;
  aspect-ratio: 1;
  display: grid;
  border-radius: 50%;
  mix-blend-mode: screen;
  transition: transform 0.1s linear;
}

.story {
  left: 0;
  place-items: center start;
  padding-left: 13%;
  background: radial-gradient(circle at 35% 35%, #c2378f, var(--magenta) 70%);
  transform: translateX(calc((1 - var(--t)) * -42%)) rotate(calc((1 - var(--t)) * -30deg));
}

.code {
  right: 0;
  place-items: center end;
  padding-right: 13%;
  background: radial-gradient(circle at 65% 35%, #26c0dc, var(--cyan) 70%);
  transform: translateX(calc((1 - var(--t)) * 42%)) rotate(calc((1 - var(--t)) * 30deg));
}

.story .serif {
  font-size: clamp(1.6rem, 3.4vw, 2.8rem);
}

.code .mono {
  font-size: clamp(1.1rem, 2.4vw, 1.9rem);
}

.core {
  position: absolute;
  top: 50%;
  left: 50%;
  color: var(--ottanio-950);
  font: 800 clamp(1.1rem, 2.2vw, 1.7rem) / 1 var(--font-heading);
  letter-spacing: -0.04em;
  opacity: calc((var(--t) - 0.8) * 5);
  transform: translate(-50%, -50%) scale(calc(0.7 + var(--t) * 0.3));
}

.orbit {
  position: absolute;
  inset: 0;
  fill: none;
  stroke: var(--line-dark);
  stroke-width: 0.25;
  stroke-dasharray: 1 2;
  animation: spin 60s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(1turn);
  }
}

/* Short or narrow screens: no pinned scroll, the circles are already together. */
@media (max-width: 900px), (max-height: 640px) {
  .venn {
    --t: 1 !important;
    height: auto;
  }

  .sticky {
    position: static;
    min-height: 0;
    padding-block: var(--section);
  }

  .grid {
    grid-template-columns: 1fr;
  }

  .stage {
    order: -1;
    max-width: 420px;
  }

  .points li {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .venn {
    --t: 1 !important;
    height: auto;
  }

  .sticky {
    position: static;
    padding-block: var(--section);
  }

  .points li {
    opacity: 1;
  }
}
</style>
