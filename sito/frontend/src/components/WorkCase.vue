<script setup lang="ts">
import { works, worksPage } from '@/content/site'
import { vReveal } from '@/motion'
import WorkCover from './art/WorkCover.vue'

defineProps<{ work: (typeof works)[number]; compact?: boolean; heading?: 'h2' | 'h3' }>()
</script>

<template>
  <article v-reveal class="case" :class="{ compact }">
    <div class="visual">
      <WorkCover :kind="work.cover" class="cover" />
      <span class="status"><span class="pulse" aria-hidden="true"></span>{{ worksPage.live }}</span>
    </div>
    <div class="info">
      <p class="kind">{{ work.kind }}</p>
      <component :is="heading ?? 'h2'" class="title">{{ work.title }}</component>
      <dl class="facts">
        <div>
          <dt>{{ worksPage.client }}</dt>
          <dd>{{ work.client }}</dd>
        </div>
        <div>
          <dt>{{ worksPage.need }}</dt>
          <dd>{{ work.need }}</dd>
        </div>
        <div v-if="!compact">
          <dt>{{ worksPage.did }}</dt>
          <dd>{{ work.did }}</dd>
        </div>
        <div>
          <dt>{{ worksPage.services }}</dt>
          <dd>
            <ul class="services">
              <li v-for="s in work.services" :key="s" class="chip">{{ s }}</li>
            </ul>
          </dd>
        </div>
      </dl>
    </div>
  </article>
</template>

<style scoped>
.case {
  display: grid;
  grid-template-columns: 1.1fr 1fr;
  align-items: start;
  gap: clamp(32px, 5vw, 80px);
}

.visual {
  position: sticky;
  top: calc(var(--header) + 24px);
  border-radius: var(--radius);
  overflow: hidden;
  box-shadow: 0 40px 80px -40px rgb(0 0 0 / 55%);
}

.cover {
  width: 100%;
  aspect-ratio: 4 / 3;
  transition: transform 1.2s var(--ease-out);
}

.case:hover .cover {
  transform: scale(1.04);
}

.status {
  position: absolute;
  top: 20px;
  left: 20px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 14px;
  border-radius: var(--pill);
  background: rgb(1 28 32 / 75%);
  backdrop-filter: blur(8px);
  color: #fff;
  font: 500 0.8rem/1.3 var(--font-mono);
}

.pulse {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #4ade80;
  box-shadow: 0 0 0 0 rgb(74 222 128 / 60%);
  animation: pulse 2s ease-out infinite;
}

@keyframes pulse {
  to {
    box-shadow: 0 0 0 10px rgb(74 222 128 / 0%);
  }
}

.info {
  display: grid;
  gap: 18px;
}

.kind {
  color: var(--cyan-light);
  font: 500 0.82rem/1.3 var(--font-mono);
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.title {
  font: 700 clamp(2.4rem, 5vw, 4.4rem) / 1 var(--font-heading);
  letter-spacing: -0.045em;
}

.facts {
  display: grid;
  margin: 12px 0 0;
  border-top: 1px solid var(--line-dark);
}

.facts > div {
  display: grid;
  grid-template-columns: 140px 1fr;
  gap: 16px;
  padding-block: 18px;
  border-bottom: 1px solid var(--line-dark);
}

dt {
  padding-top: 3px;
  color: var(--magenta-light);
  font: 500 0.78rem/1.4 var(--font-mono);
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

dd {
  margin: 0;
  color: var(--on-dark);
}

.services {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.paper .kind {
  color: var(--ottanio);
}

.paper .facts,
.paper .facts > div {
  border-color: var(--line);
}

.paper dt {
  color: var(--magenta);
}

.paper dd {
  color: var(--ink);
}

@media (max-width: 900px) {
  .case {
    grid-template-columns: 1fr;
  }

  .visual {
    position: relative;
    top: 0;
  }

  .facts > div {
    grid-template-columns: 1fr;
    gap: 6px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .pulse {
    animation: none;
  }
}
</style>
