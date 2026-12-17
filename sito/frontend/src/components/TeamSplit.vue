<script setup lang="ts">
import { team } from '@/content/site'
import { vReveal } from '@/motion'

defineProps<{ full?: boolean }>()
</script>

<template>
  <div class="split" :class="{ full }">
    <article
      v-for="(p, i) in team"
      :key="p.name"
      v-reveal="i"
      class="half"
      :class="`is-${p.voice}`"
    >
      <span class="initial" aria-hidden="true">{{ p.name.charAt(0) }}</span>
      <div class="body">
        <p class="verb" :class="p.voice">{{ p.name.split(' ')[0] }} {{ p.verb }}</p>
        <h3>{{ p.name }}</h3>
        <p class="role">{{ p.role }}</p>
        <template v-if="full">
          <p class="text">{{ p.text }}</p>
          <ul class="skills">
            <li v-for="s in p.skills" :key="s" class="chip">{{ s }}</li>
          </ul>
        </template>
      </div>
    </article>
    <span class="plus" aria-hidden="true">+</span>
  </div>
</template>

<style scoped>
.split {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.half {
  position: relative;
  display: flex;
  align-items: end;
  min-height: 440px;
  padding: clamp(28px, 4vw, 48px);
  border-radius: var(--radius);
  color: #fff;
  overflow: hidden;
  isolation: isolate;
}

.full .half {
  min-height: 620px;
}

.half.is-serif {
  background:
    radial-gradient(
      circle at 20% 10%,
      color-mix(in srgb, var(--magenta) 70%, transparent),
      transparent 60%
    ),
    var(--ottanio-800);
}

.half.is-mono {
  background:
    linear-gradient(color-mix(in srgb, var(--cyan) 16%, transparent) 1px, transparent 1px) 0 0 /
      32px 32px,
    linear-gradient(90deg, color-mix(in srgb, var(--cyan) 16%, transparent) 1px, transparent 1px) 0
      0 / 32px 32px,
    var(--ottanio-950);
}

.initial {
  position: absolute;
  top: -0.12em;
  right: 0.04em;
  z-index: -1;
  color: transparent;
  font-size: clamp(14rem, 30vw, 26rem);
  line-height: 1;
  -webkit-text-stroke: 1.5px color-mix(in srgb, #fff 26%, transparent);
  transition: transform 1.2s var(--ease-out);
}

.half.is-serif .initial {
  font-family: var(--font-serif);
  font-style: italic;
}

.half.is-mono .initial {
  font-family: var(--font-mono);
  font-weight: 300;
  -webkit-text-stroke-color: color-mix(in srgb, var(--cyan-light) 40%, transparent);
}

.half:hover .initial {
  transform: translate(-4%, 4%) scale(1.06);
}

.body {
  display: grid;
  gap: 10px;
}

.verb {
  font-size: clamp(1.8rem, 3vw, 2.6rem);
  line-height: 1;
}

.verb.serif {
  color: var(--magenta-light);
  font-size: clamp(2.1rem, 3.6vw, 3.1rem);
}

.verb.mono {
  color: var(--cyan-light);
}

h3 {
  margin-top: 14px;
  font-size: clamp(1.4rem, 2vw, 1.8rem);
}

.role {
  color: var(--on-dark);
}

.text {
  max-width: 48ch;
  margin-top: 10px;
  color: #fff;
}

.skills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 10px 0 0;
  padding: 0;
  list-style: none;
}

.plus {
  position: absolute;
  top: 50%;
  left: 50%;
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: #fff;
  color: var(--ottanio-900);
  font: 300 2rem/1 var(--font-mono);
  transform: translate(-50%, -50%);
  box-shadow: 0 0 0 10px var(--ottanio-900);
}

.paper .plus {
  box-shadow: 0 0 0 10px var(--paper);
}

@media (max-width: 860px) {
  .split {
    grid-template-columns: 1fr;
  }

  .half,
  .full .half {
    min-height: 380px;
  }
}
</style>
