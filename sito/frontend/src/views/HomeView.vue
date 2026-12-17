<script setup lang="ts">
import { home, works } from '@/content/site'
import { vReveal, vScramble } from '@/motion'
import HeroLens from '@/components/HeroLens.vue'
import MarqueeBand from '@/components/MarqueeBand.vue'
import AreaIndex from '@/components/AreaIndex.vue'
import VennSection from '@/components/VennSection.vue'
import PackageGrid from '@/components/PackageGrid.vue'
import StepsLine from '@/components/StepsLine.vue'
import WorkCase from '@/components/WorkCase.vue'
import TeamSplit from '@/components/TeamSplit.vue'
import CtaBand from '@/components/CtaBand.vue'
</script>

<template>
  <HeroLens />
  <MarqueeBand />
  <AreaIndex />
  <VennSection />
  <PackageGrid v-bind="home.packages" />
  <StepsLine />

  <section class="section" aria-labelledby="works-title">
    <div class="wrap">
      <div class="head-row">
        <div class="section-head">
          <p v-reveal v-scramble class="label">{{ home.works.label }}</p>
          <h2 id="works-title" v-reveal="1">{{ home.works.title }}</h2>
        </div>
        <RouterLink to="/lavori" class="btn btn-ghost">
          {{ home.works.all }} <span class="arrow" aria-hidden="true">→</span>
        </RouterLink>
      </div>
      <WorkCase v-for="w in works.slice(0, 1)" :key="w.title" :work="w" compact heading="h3" />
    </div>
  </section>

  <section class="section paper" aria-labelledby="team-title">
    <div class="wrap">
      <div class="head-row">
        <div class="section-head">
          <p v-reveal v-scramble class="label">{{ home.team.label }}</p>
          <h2 id="team-title" v-reveal="1">{{ home.team.title }}</h2>
          <p v-reveal="2" class="lead">{{ home.team.lead }}</p>
        </div>
        <RouterLink to="/chi-siamo" class="btn btn-ghost">
          {{ home.team.button }} <span class="arrow" aria-hidden="true">→</span>
        </RouterLink>
      </div>
      <TeamSplit />
    </div>
  </section>

  <CtaBand />
</template>

<style scoped>
.head-row {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  justify-content: space-between;
  gap: 0 32px;
  margin-bottom: clamp(24px, 4vw, 56px);
}

.head-row .section-head {
  margin-bottom: 24px;
}

.head-row .btn {
  margin-bottom: 24px;
}
</style>
