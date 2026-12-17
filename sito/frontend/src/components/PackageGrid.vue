<script setup lang="ts">
import { packages } from '@/content/site'
import { vReveal, vScramble } from '@/motion'

defineProps<{ label: string; title: string; lead: string }>()
</script>

<template>
  <section class="section" aria-labelledby="packages-title">
    <div class="wrap">
      <div class="section-head">
        <p v-reveal v-scramble class="label">{{ label }}</p>
        <h2 id="packages-title" v-reveal="1">{{ title }}</h2>
        <p v-reveal="2" class="lead">{{ lead }}</p>
      </div>
      <div class="grid">
        <article
          v-for="(p, i) in packages"
          :key="p.name"
          v-reveal="i"
          class="package"
          :class="`p${i}`"
        >
          <span class="code mono">P/0{{ i + 1 }}</span>
          <h3 class="serif">{{ p.name }}</h3>
          <p class="for">{{ p.forWho }}</p>
          <ul>
            <li v-for="item in p.includes" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.package {
  --accent: var(--cyan);
  position: relative;
  display: grid;
  align-content: start;
  gap: 16px;
  min-height: 460px;
  padding: clamp(28px, 3vw, 40px);
  border: 1px solid var(--line-dark);
  border-radius: var(--radius);
  overflow: hidden;
  isolation: isolate;
  transition: border-color 0.5s var(--ease);
}

.package::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: linear-gradient(
    160deg,
    color-mix(in srgb, var(--accent) 40%, var(--ottanio-900)),
    var(--ottanio-800)
  );
  clip-path: circle(0 at 100% 0);
  transition: clip-path 0.9s var(--ease-out);
}

.package:hover {
  border-color: color-mix(in srgb, var(--accent) 60%, transparent);
}

.package:hover::before {
  clip-path: circle(150% at 100% 0);
}

.p1 {
  --accent: var(--magenta);
}

.p2 {
  --accent: var(--teal);
}

.code {
  color: var(--cyan-light);
  font-size: 0.78rem;
}

.p1 .code {
  color: var(--magenta-light);
}

h3 {
  margin-top: 40px;
  font-size: clamp(2.4rem, 2.9vw, 3.2rem);
  line-height: 0.95;
  hyphens: auto;
  overflow-wrap: anywhere;
}

.for {
  color: var(--on-dark);
}

ul {
  display: grid;
  margin: auto 0 0;
  padding: 24px 0 0;
  list-style: none;
}

li {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-block: 10px;
  border-top: 1px solid var(--line-dark);
}

li::before {
  content: '+';
  color: var(--cyan-light);
  font-family: var(--font-mono);
}

.p1 li::before {
  color: var(--magenta-light);
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .package {
    min-height: 0;
  }

  h3 {
    margin-top: 16px;
  }
}
</style>
