<script setup lang="ts">
import { areas, packages } from '@/content/site'
import PageHero from '@/components/PageHero.vue'
import AreaArt from '@/components/art/AreaArt.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero
    eyebrow="Servizi"
    title="Tutto quello che serve per farsi conoscere e lavorare meglio"
    lead="Puoi sceglierci per un solo servizio o per un progetto completo: in entrambi i casi hai un unico gruppo di lavoro che parla la lingua della comunicazione e quella della tecnologia."
  />

  <section class="section list">
    <div class="wrap areas">
      <article v-for="a in areas" :id="a.id" :key="a.id" class="card area">
        <div class="head">
          <AreaArt :kind="a.id" class="art" />
          <div>
            <h2>{{ a.title }}</h2>
            <p class="lead">{{ a.lead }}</p>
          </div>
        </div>
        <ul class="check-list items">
          <li v-for="item in a.items" :key="item">{{ item }}</li>
        </ul>
      </article>
    </div>
  </section>

  <section class="section packages">
    <div class="wrap">
      <div class="section-head">
        <p class="eyebrow">Pacchetti</p>
        <h2>Per cominciare</h2>
        <p class="lead">
          Tre combinazioni pronte, da adattare alla tua attività. Prezzi e tempi li definiamo
          insieme dopo il primo incontro.
        </p>
      </div>
      <div class="grid">
        <article v-for="p in packages" :key="p.name" class="card package">
          <h3>{{ p.name }}</h3>
          <p class="for">{{ p.forWho }}</p>
          <ul class="check-list">
            <li v-for="item in p.includes" :key="item">{{ item }}</li>
          </ul>
        </article>
      </div>
    </div>
  </section>

  <CtaBand />
</template>

<style scoped>
.list {
  padding-top: 0;
}

.areas {
  display: grid;
  gap: 24px;
}

.area {
  display: grid;
  grid-template-columns: 1.1fr 1fr;
  gap: 32px;
  padding: clamp(28px, 4vw, 48px);
  scroll-margin-top: 96px;
}

.head {
  display: flex;
  gap: 24px;
  align-items: start;
}

.head h2 {
  font-size: clamp(1.6rem, 3vw, 2.2rem);
}

.head .lead {
  margin-top: 10px;
}

.art {
  flex: none;
  width: 80px;
  height: 80px;
}

.items {
  grid-template-columns: 1fr 1fr;
  align-content: center;
  column-gap: 24px;
}

.packages {
  background: var(--surface);
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}

.package {
  display: grid;
  align-content: start;
  gap: 14px;
  padding: 32px;
  background: var(--paper);
  box-shadow: none;
}

.for {
  color: var(--muted);
}

@media (max-width: 900px) {
  .area,
  .grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 520px) {
  .head {
    flex-direction: column;
  }

  .items {
    grid-template-columns: 1fr;
  }
}
</style>
