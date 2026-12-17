<script setup lang="ts">
import { marquee } from '@/content/site'

const back = [...marquee].reverse()
</script>

<template>
  <div class="bands" aria-hidden="true">
    <div class="band back">
      <div class="track reverse">
        <template v-for="n in 2" :key="n">
          <span v-for="(m, i) in back" :key="`${n}${m}`" :class="i % 2 ? 'serif' : 'mono'">
            {{ m }}
          </span>
        </template>
      </div>
    </div>
    <div class="band front">
      <div class="track">
        <template v-for="n in 2" :key="n">
          <span v-for="(m, i) in marquee" :key="`${n}${m}`" :class="i % 2 ? 'mono' : 'serif'">
            {{ m }}
          </span>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bands {
  position: relative;
  z-index: 1;
  display: grid;
  padding-block: clamp(36px, 5vw, 64px);
  overflow: hidden;
  background: linear-gradient(var(--ottanio-900) 50%, var(--paper) 50%);
}

.band {
  grid-area: 1 / 1;
  width: 110%;
  margin-left: -5%;
  padding-block: clamp(14px, 2vw, 22px);
  overflow: hidden;
}

.front {
  z-index: 1;
  background: var(--magenta);
  transform: rotate(-3deg);
  box-shadow: 0 18px 40px -24px rgb(0 0 0 / 45%);
}

.back {
  background: var(--cyan-light);
  color: var(--ottanio-950);
  transform: rotate(3.4deg);
}

.track {
  display: flex;
  width: max-content;
  animation: slide 48s linear infinite;
}

.track.reverse {
  animation-direction: reverse;
  animation-duration: 60s;
}

.bands:hover .track {
  animation-play-state: paused;
}

.track span {
  display: inline-flex;
  align-items: center;
  gap: clamp(20px, 3vw, 40px);
  padding-right: clamp(20px, 3vw, 40px);
  font-size: clamp(1.6rem, 3.6vw, 3.2rem);
  line-height: 1.1;
  white-space: nowrap;
}

.track .serif {
  font-size: clamp(1.9rem, 4.2vw, 3.7rem);
}

.track span::after {
  content: '';
  width: 0.36em;
  height: 0.36em;
  border-radius: 50%;
  border: 2px solid currentColor;
}

@keyframes slide {
  to {
    transform: translateX(-50%);
  }
}
</style>
