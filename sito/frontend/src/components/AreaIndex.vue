<script setup lang="ts">
import { ref } from 'vue'
import { areas, home } from '@/content/site'
import { vReveal, vScramble } from '@/motion'

const open = ref(0)
</script>

<template>
  <section class="section paper" aria-labelledby="areas-title">
    <div class="wrap">
      <div class="section-head">
        <p v-reveal v-scramble class="label">{{ home.areas.label }}</p>
        <h2 id="areas-title" v-reveal="1">{{ home.areas.title }}</h2>
      </div>
      <div class="index">
        <article
          v-for="(a, i) in areas"
          :key="a.id"
          v-reveal="i"
          class="row"
          :class="{ open: open === i }"
        >
          <h3>
            <button
              :id="`area-${a.id}`"
              type="button"
              class="head"
              :aria-expanded="open === i"
              :aria-controls="`panel-${a.id}`"
              @click="open = open === i ? -1 : i"
            >
              <span class="num mono">0{{ i + 1 }}</span>
              <span class="name">{{ a.title }}</span>
              <span class="plus" aria-hidden="true"></span>
            </button>
          </h3>
          <div
            :id="`panel-${a.id}`"
            class="panel"
            role="region"
            :aria-labelledby="`area-${a.id}`"
            :inert="open !== i"
          >
            <div class="panel-inner">
              <p class="lead">{{ a.lead }}</p>
              <ul class="items">
                <li v-for="(item, j) in a.items" :key="item" :style="{ '--d': j }">
                  <span class="mono">{{ String(j + 1).padStart(2, '0') }}</span>{{ item }}
                </li>
              </ul>
              <RouterLink :to="`/servizi#${a.id}`" class="btn btn-ghost more">
                Scopri di più <span class="arrow" aria-hidden="true">→</span>
              </RouterLink>
            </div>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.index {
  border-top: 1px solid var(--line);
}

.row {
  border-bottom: 1px solid var(--line);
}

h3 {
  font-size: inherit;
}

.head {
  position: relative;
  display: grid;
  grid-template-columns: 72px 1fr auto;
  align-items: center;
  gap: 16px;
  width: 100%;
  padding: clamp(24px, 3.4vw, 40px) 0;
  border: 0;
  background: none;
  color: var(--ink);
  text-align: left;
  cursor: pointer;
}

.head::before {
  content: '';
  position: absolute;
  left: 0;
  bottom: -1px;
  width: 100%;
  height: 2px;
  background: var(--magenta);
  transform: scaleX(0);
  transform-origin: left;
  transition: transform 0.7s var(--ease-out);
}

.head:hover::before,
.open .head::before {
  transform: scaleX(1);
}

.num {
  align-self: start;
  padding-top: 0.9em;
  color: var(--magenta);
  font-size: 0.9rem;
}

.name {
  font: 700 clamp(2rem, 5.4vw, 4.6rem) / 1 var(--font-heading);
  letter-spacing: -0.045em;
  transition:
    transform 0.6s var(--ease-out),
    color 0.4s var(--ease);
}

.head:hover .name,
.open .name {
  color: var(--ottanio);
  transform: translateX(14px);
}

.plus {
  position: relative;
  width: 56px;
  height: 56px;
  border: 1px solid var(--line);
  border-radius: 50%;
  transition:
    transform 0.6s var(--ease-out),
    background-color 0.4s var(--ease),
    border-color 0.4s var(--ease);
}

.plus::before,
.plus::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 18px;
  height: 1.5px;
  background: currentColor;
  transform: translate(-50%, -50%);
}

.plus::after {
  transform: translate(-50%, -50%) rotate(90deg);
}

.open .plus {
  border-color: var(--ottanio);
  background: var(--ottanio);
  color: #fff;
  transform: rotate(135deg);
}

.panel {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.7s var(--ease-out);
}

.open .panel {
  grid-template-rows: 1fr;
}

.panel-inner {
  display: grid;
  grid-template-columns: 72px 1fr 1.4fr;
  gap: 16px 32px;
  min-height: 0;
  overflow: hidden;
}

.panel-inner .lead {
  grid-column: 2;
  padding-bottom: 40px;
  color: var(--ink);
  font: 400 clamp(1.5rem, 2.4vw, 2.1rem) / 1.2 var(--font-serif);
  font-style: italic;
}

.items {
  grid-column: 3;
  grid-row: 1 / span 2;
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-content: start;
  gap: 0 32px;
  margin: 0;
  padding: 0 0 40px;
  list-style: none;
}

.items li {
  display: flex;
  gap: 14px;
  align-items: baseline;
  padding-block: 12px;
  border-bottom: 1px dashed var(--line);
  opacity: 0;
  transform: translateY(12px);
  transition:
    opacity 0.5s var(--ease),
    transform 0.6s var(--ease-out);
}

.open .items li {
  opacity: 1;
  transform: none;
  transition-delay: calc(var(--d) * 50ms + 150ms);
}

.items .mono {
  color: var(--ottanio);
  font-size: 0.78rem;
}

.more {
  grid-column: 2;
  align-self: end;
  justify-self: start;
  margin-bottom: 40px;
}

@media (max-width: 860px) {
  .head {
    grid-template-columns: 40px 1fr auto;
  }

  .plus {
    width: 44px;
    height: 44px;
  }

  .panel-inner {
    grid-template-columns: 1fr;
  }

  .panel-inner .lead,
  .more {
    grid-column: 1;
    padding-bottom: 8px;
  }

  .items {
    grid-column: 1;
    grid-row: auto;
    grid-template-columns: 1fr;
    padding-bottom: 16px;
  }

  .head:hover .name,
  .open .name {
    transform: none;
  }
}
</style>
