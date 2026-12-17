<script setup lang="ts">
import { home, steps } from '@/content/site'
import { vReveal, vScramble } from '@/motion'
</script>

<template>
  <section class="section paper" aria-labelledby="steps-title">
    <div class="wrap">
      <div class="section-head">
        <p v-reveal v-scramble class="label">{{ home.steps.label }}</p>
        <h2 id="steps-title" v-reveal="1">{{ home.steps.title }}</h2>
      </div>
      <ol v-reveal class="steps">
        <li v-for="(s, i) in steps" :key="s.title" :style="{ '--i': i }">
          <span class="dot" aria-hidden="true"></span>
          <span class="num mono">{{ String(i + 1).padStart(2, '0') }}/0{{ steps.length }}</span>
          <h3>{{ s.title }}</h3>
          <p>{{ s.text }}</p>
        </li>
      </ol>
    </div>
  </section>
</template>

<style scoped>
.steps {
  position: relative;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 32px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.steps::before,
.steps::after {
  content: '';
  position: absolute;
  top: 9px;
  left: 0;
  right: 0;
  height: 2px;
  background: var(--line);
}

.steps::after {
  background: linear-gradient(90deg, var(--magenta), var(--ottanio), var(--cyan));
  transform: scaleX(0);
  transform-origin: left;
  transition: transform 1.8s var(--ease-out) 0.2s;
}

.steps.in::after {
  transform: scaleX(1);
}

.js .steps[data-reveal] {
  opacity: 1;
  transform: none;
}

li {
  position: relative;
  display: grid;
  align-content: start;
  gap: 12px;
  padding-top: 44px;
}

.dot {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 1;
  width: 20px;
  height: 20px;
  border: 2px solid var(--ottanio);
  border-radius: 50%;
  background: var(--paper);
  transform: scale(0);
  transition:
    transform 0.6s var(--ease-out),
    background-color 0.4s var(--ease);
  transition-delay: calc(var(--i) * 0.4s + 0.3s);
}

.in .dot {
  transform: scale(1);
  background: var(--ottanio);
}

.num {
  color: var(--magenta);
  font-size: 0.8rem;
}

h3 {
  font-size: clamp(1.4rem, 2vw, 1.8rem);
}

li p {
  color: var(--muted);
}

li > :not(.dot) {
  opacity: 0;
  transform: translateY(16px);
  transition:
    opacity 0.6s var(--ease),
    transform 0.8s var(--ease-out);
  transition-delay: calc(var(--i) * 0.4s + 0.4s);
}

.in li > :not(.dot) {
  opacity: 1;
  transform: none;
}

@media (max-width: 900px) {
  .steps {
    grid-template-columns: 1fr;
    gap: 8px;
    padding-left: 44px;
  }

  .steps::before,
  .steps::after {
    top: 0;
    bottom: 0;
    left: 9px;
    right: auto;
    width: 2px;
    height: auto;
  }

  .steps::after {
    transform: scaleY(0);
    transform-origin: top;
  }

  .steps.in::after {
    transform: scaleY(1);
  }

  li {
    padding: 0 0 32px;
  }

  .dot {
    left: -44px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .steps::after {
    transform: none;
  }

  .dot,
  li > :not(.dot) {
    opacity: 1;
    transform: none;
  }
}
</style>
