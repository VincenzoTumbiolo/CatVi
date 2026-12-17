<script setup lang="ts">
import { about } from '@/content/site'
import PageHero from '@/components/PageHero.vue'
import TeamSplit from '@/components/TeamSplit.vue'
import VennSection from '@/components/VennSection.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <PageHero :label="about.label" :title="about.title" :lead="about.lead" />
  <section class="section people">
    <div class="wrap">
      <TeamSplit full />
    </div>
  </section>
  <VennSection />
  <CtaBand />
</template>

<style scoped>
.people {
  padding-top: 0;
}
</style>
