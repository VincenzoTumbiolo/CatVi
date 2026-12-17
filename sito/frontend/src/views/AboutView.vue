<script setup lang="ts">
import { about, team, why } from '@/content/site'
import PageHero from '@/components/PageHero.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero eyebrow="Chi siamo" :title="about.title" :lead="about.lead" />

  <section class="section people">
    <div class="wrap grid">
      <article v-for="(p, i) in team" :key="p.name" class="card person">
        <div class="portrait" :class="`c${i}`" aria-hidden="true">
          <span>{{ p.name.charAt(0) }}</span>
        </div>
        <div class="body">
          <p class="role">{{ p.role }}</p>
          <h2>{{ p.name }}</h2>
          <p class="text">{{ p.text }}</p>
          <ul class="skills">
            <li v-for="s in p.skills" :key="s" class="tag">{{ s }}</li>
          </ul>
        </div>
      </article>
    </div>
  </section>

  <section class="section section-dark">
    <div class="wrap">
      <div class="section-head">
        <p class="eyebrow">Il nostro tratto</p>
        <h2>{{ why.title }}</h2>
        <p class="lead">{{ why.lead }}</p>
      </div>
      <ul class="points">
        <li v-for="p in why.points" :key="p.title">
          <h3>{{ p.title }}</h3>
          <p>{{ p.text }}</p>
        </li>
      </ul>
    </div>
  </section>

  <CtaBand />
</template>

<style scoped>
.people {
  padding-top: 0;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.person {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.portrait {
  display: grid;
  place-items: center;
  height: 220px;
  background: var(--cyan-soft);
}

.portrait span {
  display: grid;
  place-items: center;
  width: 110px;
  height: 160px;
  border-radius: var(--pill);
  background: var(--magenta);
  color: #fff;
  font: 800 3.4rem/1 var(--font-heading);
}

.portrait.c1 {
  background: var(--magenta-soft);
}

.portrait.c1 span {
  background: var(--petrol);
}

.body {
  display: grid;
  gap: 14px;
  padding: 32px;
}

.role {
  color: var(--magenta);
  font-size: 0.85rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.body h2 {
  font-size: 2rem;
}

.text {
  color: var(--muted);
}

.skills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 6px 0 0;
  padding: 0;
  list-style: none;
}

.points {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 32px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.points li {
  display: grid;
  gap: 10px;
  padding-top: 20px;
  border-top: 3px solid var(--cyan);
}

.points p {
  color: rgb(255 255 255 / 78%);
}

@media (max-width: 860px) {
  .grid,
  .points {
    grid-template-columns: 1fr;
  }
}
</style>
