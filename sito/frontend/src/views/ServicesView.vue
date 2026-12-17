<script setup lang="ts">
import { areas, home, servicesPage } from '@/content/site'
import { vReveal } from '@/motion'
import PageHero from '@/components/PageHero.vue'
import PackageGrid from '@/components/PackageGrid.vue'
import StepsLine from '@/components/StepsLine.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero :label="servicesPage.label" :title="servicesPage.title" :lead="servicesPage.lead" />

  <section class="section paper">
    <div class="wrap areas">
      <article v-for="(a, i) in areas" :id="a.id" :key="a.id" class="area">
        <div class="side">
          <span class="num mono">0{{ i + 1 }}/0{{ areas.length }}</span>
          <h2>{{ a.title }}</h2>
          <p class="lead">{{ a.lead }}</p>
        </div>
        <ul class="items">
          <li v-for="(item, j) in a.items" :key="item" v-reveal="j">
            <span class="mono">{{ String(j + 1).padStart(2, '0') }}</span>
            <span class="item">{{ item }}</span>
            <span class="arrow" aria-hidden="true">→</span>
          </li>
        </ul>
      </article>
    </div>
  </section>

  <PackageGrid
    :label="home.packages.label"
    :title="servicesPage.packagesTitle"
    :lead="servicesPage.packagesLead"
  />
  <StepsLine />
  <CtaBand />
</template>

<style scoped>
.areas {
  display: grid;
  gap: clamp(72px, 10vw, 140px);
}

.area {
  display: grid;
  grid-template-columns: 0.9fr 1.1fr;
  align-items: start;
  gap: clamp(32px, 6vw, 96px);
  scroll-margin-top: var(--header);
}

.side {
  position: sticky;
  top: calc(var(--header) + 32px);
  display: grid;
  gap: 18px;
}

.num {
  color: var(--magenta);
  font-size: 0.85rem;
}

.side h2 {
  font-size: clamp(2.2rem, 4.6vw, 4rem);
}

.side .lead {
  color: var(--ink);
  font: 400 clamp(1.4rem, 2.2vw, 1.9rem) / 1.2 var(--font-serif);
  font-style: italic;
}

.items {
  margin: 0;
  padding: 0;
  list-style: none;
  border-top: 1px solid var(--line);
}

.items li {
  position: relative;
  display: grid;
  grid-template-columns: 48px 1fr auto;
  align-items: center;
  gap: 16px;
  padding: clamp(20px, 2.6vw, 30px) 8px;
  border-bottom: 1px solid var(--line);
  isolation: isolate;
}

.items li::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: var(--ottanio);
  transform: scaleY(0);
  transform-origin: bottom;
  transition: transform 0.5s var(--ease-out);
}

.items li:hover::before {
  transform: scaleY(1);
}

.items .mono {
  color: var(--ottanio);
  font-size: 0.8rem;
  transition: color 0.3s var(--ease);
}

.item {
  font: 600 clamp(1.2rem, 2vw, 1.6rem) / 1.2 var(--font-heading);
  letter-spacing: -0.02em;
  transition:
    color 0.3s var(--ease),
    transform 0.5s var(--ease-out);
}

.items .arrow {
  color: var(--ottanio);
  opacity: 0;
  transform: translateX(-10px);
  transition:
    opacity 0.3s var(--ease),
    transform 0.5s var(--ease-out),
    color 0.3s var(--ease);
}

.items li:hover .item,
.items li:hover .mono,
.items li:hover .arrow {
  color: #fff;
}

.items li:hover .item {
  transform: translateX(8px);
}

.items li:hover .arrow {
  opacity: 1;
  transform: none;
}

@media (max-width: 860px) {
  .area {
    grid-template-columns: 1fr;
  }

  .side {
    position: static;
  }
}
</style>
