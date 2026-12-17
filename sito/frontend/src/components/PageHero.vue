<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ label: string; title: string; lead?: string }>()
const words = computed(() => props.title.split(' '))
</script>

<template>
  <section class="page-hero">
    <svg class="venn" viewBox="0 0 300 200" aria-hidden="true">
      <circle cx="100" cy="100" r="92" />
      <circle cx="200" cy="100" r="92" />
    </svg>
    <div class="wrap inner">
      <p class="label">{{ label }}</p>
      <h1>
        <template v-for="(w, i) in words" :key="i">
          <span class="rise" :style="{ '--d': i }"
            ><span>{{ w }}</span></span
          >{{ i < words.length - 1 ? ' ' : '' }}
        </template>
      </h1>
      <p v-if="lead" class="lead">{{ lead }}</p>
    </div>
  </section>
</template>

<style scoped>
.page-hero {
  position: relative;
  padding-block: calc(var(--header) + clamp(56px, 10vw, 140px)) clamp(56px, 8vw, 110px);
  overflow: hidden;
}

.inner {
  position: relative;
  display: grid;
  gap: 28px;
}

h1 {
  max-width: 16ch;
  font-size: clamp(2.6rem, 6.8vw, 6.4rem);
  letter-spacing: -0.045em;
}

.lead {
  animation: fade 1s var(--ease-out) 0.5s both;
}

.venn {
  position: absolute;
  top: 50%;
  right: -12vw;
  width: min(70vw, 900px);
  fill: none;
  stroke: var(--line-dark);
  stroke-width: 0.6;
  transform: translateY(-50%);
  animation: turn 40s linear infinite;
}

.venn circle:first-child {
  stroke: color-mix(in srgb, var(--magenta-light) 30%, transparent);
}

.venn circle:last-child {
  stroke: color-mix(in srgb, var(--cyan-light) 30%, transparent);
}

@keyframes turn {
  to {
    transform: translateY(-50%) rotate(1turn);
  }
}

@keyframes fade {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
}
</style>
