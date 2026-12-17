<script setup lang="ts">
import type { works } from '@/content/site'
import WorkCover from './art/WorkCover.vue'

defineProps<{ work: (typeof works)[number] }>()
</script>

<template>
  <article class="card work">
    <WorkCover :kind="work.cover" class="cover" />
    <div class="body">
      <p class="kind">{{ work.kind }}</p>
      <h3>{{ work.title }}</h3>
      <p class="text">{{ work.text }}</p>
      <a v-if="work.url" :href="work.url" target="_blank" rel="noopener" class="more">
        Visita il sito <span aria-hidden="true">→</span>
      </a>
      <span v-else-if="work.soon" class="tag">Portfolio in preparazione</span>
    </div>
  </article>
</template>

<style scoped>
.work {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.cover {
  width: 100%;
  aspect-ratio: 16 / 10;
}

.body {
  display: grid;
  align-content: start;
  justify-items: start;
  gap: 10px;
  padding: 24px 26px 28px;
}

.kind {
  color: var(--magenta);
  font-size: 0.82rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.text {
  color: var(--muted);
}

.more {
  margin-top: 6px;
  font-weight: 600;
  text-decoration: none;
}
</style>
