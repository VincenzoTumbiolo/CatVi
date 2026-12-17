<script setup lang="ts">
import { upcoming, works, worksPage } from '@/content/site'
import { vReveal, vScramble } from '@/motion'
import PageHero from '@/components/PageHero.vue'
import WorkCase from '@/components/WorkCase.vue'
import WorkCover from '@/components/art/WorkCover.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero :label="worksPage.label" :title="worksPage.title" :lead="worksPage.lead" />

  <section class="section paper cases">
    <div class="wrap list">
      <WorkCase v-for="w in works" :key="w.title" :work="w" />
    </div>
  </section>

  <section class="section" aria-labelledby="soon-title">
    <div class="wrap">
      <div class="section-head">
        <p v-reveal v-scramble class="label">{{ worksPage.soonLabel }}</p>
        <h2 id="soon-title" v-reveal="1">{{ worksPage.soonTitle }}</h2>
        <p v-reveal="2" class="lead">{{ worksPage.soonLead }}</p>
      </div>
      <div class="grid">
        <article v-for="(u, i) in upcoming" :key="u.title" v-reveal="i" class="soon">
          <div class="soon-visual">
            <WorkCover :kind="u.cover" class="soon-cover" />
            <span class="chip badge">{{ worksPage.soon }}</span>
          </div>
          <p class="soon-kind">{{ u.kind }}</p>
          <h3>{{ u.title }}</h3>
          <p class="soon-text">{{ u.text }}</p>
        </article>
        <RouterLink v-reveal="upcoming.length" to="/contatti" class="next">
          <span class="next-plus" aria-hidden="true">+</span>
          <h3 class="serif">{{ worksPage.nextTitle }}</h3>
          <p>{{ worksPage.nextText }}</p>
          <span class="next-go">
            {{ worksPage.nextButton }} <span class="arrow" aria-hidden="true">→</span>
          </span>
        </RouterLink>
      </div>
    </div>
  </section>

  <CtaBand />
</template>

<style scoped>
.list {
  display: grid;
  gap: clamp(80px, 10vw, 140px);
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.soon {
  display: grid;
  align-content: start;
  gap: 10px;
}

.soon-visual {
  position: relative;
  margin-bottom: 12px;
  border-radius: var(--radius);
  overflow: hidden;
}

.soon-cover {
  width: 100%;
  aspect-ratio: 4 / 3;
  filter: saturate(0.5) brightness(0.8);
  transition: filter 0.6s var(--ease);
}

.soon:hover .soon-cover {
  filter: none;
}

.badge {
  position: absolute;
  top: 16px;
  left: 16px;
  background: rgb(1 28 32 / 75%);
  color: #fff;
}

.soon-kind {
  color: var(--cyan-light);
  font: 500 0.78rem/1.3 var(--font-mono);
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.soon h3 {
  font-size: clamp(1.5rem, 2.2vw, 2rem);
}

.soon-text {
  color: var(--on-dark);
}

.next {
  position: relative;
  display: grid;
  align-content: end;
  gap: 14px;
  min-height: 100%;
  padding: clamp(28px, 3vw, 40px);
  border-radius: var(--radius);
  background: var(--magenta);
  color: #fff;
  text-decoration: none;
  overflow: hidden;
  isolation: isolate;
}

.next::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: radial-gradient(circle at 100% 0, #c2378f, transparent 60%);
  transition: transform 0.8s var(--ease-out);
}

.next:hover::before {
  transform: scale(1.6);
}

.next-plus {
  position: absolute;
  top: 24px;
  right: 28px;
  font: 300 3.4rem/1 var(--font-mono);
  transition: transform 0.6s var(--ease-out);
}

.next:hover .next-plus {
  transform: rotate(90deg);
}

.next h3 {
  max-width: 10ch;
  font-size: clamp(2.2rem, 3.2vw, 3rem);
  line-height: 1;
}

.next p {
  color: rgb(255 255 255 / 85%);
}

.next-go {
  display: inline-flex;
  gap: 10px;
  margin-top: 10px;
  font-weight: 600;
}

.next:hover .arrow {
  transform: translateX(6px);
}

.next .arrow {
  transition: transform 0.4s var(--ease-out);
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .next {
    min-height: 320px;
  }
}
</style>
