<script setup lang="ts">
import { cta } from '@/content/site'
</script>

<template>
  <section class="section section-dark band">
    <div class="wrap inner">
      <div class="pills" aria-hidden="true"><span></span><span></span><span></span></div>
      <h2>{{ cta.title }}</h2>
      <p class="lead">{{ cta.text }}</p>
      <RouterLink to="/contatti" class="btn btn-primary">{{ cta.button }}</RouterLink>
    </div>
  </section>
</template>

<style scoped>
.band {
  position: relative;
  overflow: hidden;
}

.inner {
  position: relative;
  display: grid;
  justify-items: start;
  gap: 24px;
}

h2 {
  max-width: 18ch;
}

.pills {
  position: absolute;
  right: var(--gutter);
  top: 50%;
  display: flex;
  gap: 18px;
  transform: translateY(-50%) rotate(14deg);
  opacity: 0.9;
}

.pills span {
  width: 64px;
  height: 220px;
  border-radius: var(--pill);
  background: var(--cyan);
}

.pills span:nth-child(2) {
  margin-top: 60px;
  background: var(--teal);
}

.pills span:nth-child(3) {
  background: var(--magenta);
}

@media (max-width: 900px) {
  .pills {
    display: none;
  }
}
</style>
