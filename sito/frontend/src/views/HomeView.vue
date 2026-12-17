<script setup lang="ts">
import { hero, areas, why, packages, steps, works, team } from '@/content/site'
import HeroArt from '@/components/art/HeroArt.vue'
import AreaArt from '@/components/art/AreaArt.vue'
import WorkCard from '@/components/WorkCard.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <section class="hero">
    <div class="wrap hero-grid">
      <div class="hero-text">
        <p class="eyebrow">{{ hero.eyebrow }}</p>
        <h1>{{ hero.title }}</h1>
        <p class="lead">{{ hero.lead }}</p>
        <div class="actions">
          <RouterLink to="/contatti" class="btn btn-primary">{{ hero.primary }}</RouterLink>
          <RouterLink to="/servizi" class="btn btn-ghost">{{ hero.secondary }}</RouterLink>
        </div>
      </div>
      <HeroArt class="hero-art" />
    </div>
  </section>

  <section class="section areas" aria-labelledby="areas-title">
    <div class="wrap">
      <div class="section-head">
        <p class="eyebrow">Cosa facciamo</p>
        <h2 id="areas-title">Tre modi per far crescere la tua attività</h2>
      </div>
      <div class="area-grid">
        <article v-for="a in areas" :key="a.id" class="card area">
          <AreaArt :kind="a.id" class="area-art" />
          <h3>{{ a.title }}</h3>
          <p class="area-lead">{{ a.lead }}</p>
          <ul class="check-list">
            <li v-for="item in a.items.slice(0, 4)" :key="item">{{ item }}</li>
          </ul>
          <RouterLink :to="`/servizi#${a.id}`" class="more">
            Scopri di più <span aria-hidden="true">→</span>
          </RouterLink>
        </article>
      </div>
    </div>
  </section>

  <section class="section section-dark" aria-labelledby="why-title">
    <div class="wrap why">
      <div class="section-head">
        <p class="eyebrow">Il nostro tratto</p>
        <h2 id="why-title">{{ why.title }}</h2>
        <p class="lead">{{ why.lead }}</p>
      </div>
      <ol class="points">
        <li v-for="(p, i) in why.points" :key="p.title">
          <span class="num">0{{ i + 1 }}</span>
          <h3>{{ p.title }}</h3>
          <p>{{ p.text }}</p>
        </li>
      </ol>
    </div>
  </section>

  <section class="section" aria-labelledby="packages-title">
    <div class="wrap">
      <div class="section-head">
        <p class="eyebrow">Pacchetti</p>
        <h2 id="packages-title">Il racconto e lo strumento, nello stesso pacchetto</h2>
        <p class="lead">
          Ogni pacchetto si adatta alla tua attività: il preventivo lo facciamo insieme, dopo averti
          ascoltato.
        </p>
      </div>
      <div class="package-grid">
        <article v-for="(p, i) in packages" :key="p.name" class="card package" :class="`p${i}`">
          <h3>{{ p.name }}</h3>
          <p class="for">{{ p.forWho }}</p>
          <ul class="check-list">
            <li v-for="item in p.includes" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>
    </div>
  </section>

  <section class="section steps-section" aria-labelledby="steps-title">
    <div class="wrap">
      <div class="section-head">
        <p class="eyebrow">Come lavoriamo</p>
        <h2 id="steps-title">Dal primo caffè alla consegna</h2>
      </div>
      <ol class="steps">
        <li v-for="(s, i) in steps" :key="s.title">
          <span class="step-num">{{ i + 1 }}</span>
          <h3>{{ s.title }}</h3>
          <p>{{ s.text }}</p>
        </li>
      </ol>
    </div>
  </section>

  <section class="section" aria-labelledby="works-title">
    <div class="wrap">
      <div class="section-head row">
        <div>
          <p class="eyebrow">Lavori</p>
          <h2 id="works-title">Alcune cose che abbiamo fatto</h2>
        </div>
        <RouterLink to="/lavori" class="btn btn-ghost">Tutti i lavori</RouterLink>
      </div>
      <div class="work-grid">
        <WorkCard v-for="w in works.slice(0, 3)" :key="w.title" :work="w" />
      </div>
    </div>
  </section>

  <section class="section team-section" aria-labelledby="team-title">
    <div class="wrap team">
      <div>
        <p class="eyebrow">Chi siamo</p>
        <h2 id="team-title">Due mestieri, una squadra</h2>
        <p class="lead">
          Caterina racconta, Vincenzo costruisce. Insieme seguiamo il tuo progetto dall’inizio alla
          fine.
        </p>
        <RouterLink to="/chi-siamo" class="btn btn-ghost">Conosciamoci</RouterLink>
      </div>
      <ul class="people">
        <li v-for="(p, i) in team" :key="p.name" class="card person">
          <span class="avatar" :class="`a${i}`" aria-hidden="true">{{ p.name.charAt(0) }}</span>
          <div>
            <h3>{{ p.name }}</h3>
            <p>{{ p.role }}</p>
          </div>
        </li>
      </ul>
    </div>
  </section>

  <CtaBand />
</template>

<style scoped>
.hero {
  padding-block: clamp(40px, 7vw, 96px) clamp(48px, 8vw, 112px);
  overflow: hidden;
}

.hero-grid {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  align-items: center;
  gap: clamp(32px, 5vw, 72px);
}

.hero-text {
  display: grid;
  gap: 24px;
}

.hero-text .eyebrow {
  margin-bottom: 0;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 8px;
}

.hero-art {
  width: 100%;
  max-width: 540px;
  justify-self: center;
}

.areas {
  padding-top: 0;
}

.area-grid,
.package-grid,
.work-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}

.area {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 32px;
}

.area-art {
  width: 72px;
  height: 72px;
}

.area-lead {
  color: var(--muted);
}

.area .check-list {
  flex: 1;
  align-content: start;
}

.more {
  font-weight: 600;
  text-decoration: none;
}

.points {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.points li {
  display: grid;
  align-content: start;
  gap: 12px;
  padding: 32px;
  border: 1px solid rgb(255 255 255 / 14%);
  border-radius: var(--radius);
  background: rgb(255 255 255 / 4%);
}

.points p {
  color: rgb(255 255 255 / 78%);
}

.num {
  color: var(--cyan);
  font: 700 1rem/1 var(--font-heading);
}

.package {
  display: grid;
  align-content: start;
  gap: 14px;
  padding: 32px;
  border-top: 10px solid var(--cyan);
}

.package.p1 {
  border-top-color: var(--magenta);
}

.package.p2 {
  border-top-color: var(--teal);
}

.package h3 {
  font-size: 1.7rem;
}

.for {
  color: var(--muted);
}

.steps-section {
  background: var(--surface);
}

.steps {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 32px;
  margin: 0;
  padding: 0;
  list-style: none;
  counter-reset: step;
}

.steps li {
  display: grid;
  align-content: start;
  gap: 12px;
}

.steps p {
  color: var(--muted);
}

.step-num {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border-radius: var(--pill);
  background: var(--magenta-soft);
  color: var(--magenta);
  font: 800 1.4rem/1 var(--font-heading);
}

.section-head.row {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  justify-content: space-between;
  max-width: none;
}

.section-head.row .eyebrow {
  margin-bottom: 18px;
}

.team-section {
  padding-top: 0;
}

.team {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  gap: 48px;
}

.team > div {
  display: grid;
  justify-items: start;
  gap: 20px;
}

.team .eyebrow {
  margin-bottom: 0;
}

.people {
  display: grid;
  gap: 16px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.person {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 20px 24px;
}

.person p {
  color: var(--muted);
}

.avatar {
  display: grid;
  flex: none;
  place-items: center;
  width: 64px;
  height: 88px;
  border-radius: var(--pill);
  background: var(--magenta);
  color: #fff;
  font: 800 1.8rem/1 var(--font-heading);
}

.avatar.a1 {
  background: var(--cyan);
}

@media (max-width: 960px) {
  .hero-grid,
  .team {
    grid-template-columns: 1fr;
  }

  .hero-art {
    max-width: 440px;
  }

  .area-grid,
  .package-grid,
  .work-grid,
  .points {
    grid-template-columns: 1fr;
  }

  .steps {
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 560px) {
  .steps {
    grid-template-columns: 1fr;
  }
}

@media (min-width: 561px) and (max-width: 960px) {
  .work-grid {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
