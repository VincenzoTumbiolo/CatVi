<script setup lang="ts">
import { works } from '@/content/site'
import PageHero from '@/components/PageHero.vue'
import WorkCard from '@/components/WorkCard.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero
    eyebrow="Lavori"
    title="Progetti veri, in produzione"
    lead="Piattaforme, siti e portali già usati ogni giorno, e il portfolio di foto e video che stiamo preparando."
  />
  <section class="section works">
    <div class="wrap grid">
      <WorkCard v-for="w in works" :key="w.title" :work="w" />
    </div>
  </section>
  <CtaBand />
</template>

<style scoped>
.works {
  padding-top: 0;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
}
</style>
