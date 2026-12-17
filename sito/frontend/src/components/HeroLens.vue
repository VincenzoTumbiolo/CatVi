<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { hero, lens } from '@/content/site'
import { canHover, reducedMotion } from '@/motion'

const words = hero.title.split(' ').map((text) => ({ text, voice: hero.voices[text] }))

const root = ref<HTMLElement | null>(null)
const coords = ref<HTMLElement | null>(null)
const title = ref<HTMLElement | null>(null)
const pointer = ref(true)

const target = { x: 0, y: 0, r: 0 }
const cur = { x: 0, y: 0, r: 0 }
let following = false
let frame = 0
let start = 0
let io: IntersectionObserver | undefined

const radius = (w: number) => Math.max(96, Math.min(210, w * 0.14))

function paint() {
  const el = root.value
  if (!el) return
  el.style.setProperty('--x', `${cur.x.toFixed(1)}px`)
  el.style.setProperty('--y', `${cur.y.toFixed(1)}px`)
  el.style.setProperty('--r', `${cur.r.toFixed(1)}px`)
  if (coords.value) coords.value.textContent = `x ${Math.round(cur.x)} · y ${Math.round(cur.y)}`
}

// Without a mouse on the hero the lens wanders over the title along a slow figure-eight, so it
// never covers the text below.
function autopilot(now: number) {
  const el = root.value
  if (!el || !title.value) return
  const t = (now - start) / 1000
  const r = radius(el.clientWidth)
  const box = title.value.getBoundingClientRect()
  const top = box.top - el.getBoundingClientRect().top
  const left = box.left - el.getBoundingClientRect().left
  const spanX = Math.max(0, Math.min(box.width, el.clientWidth - left) - r * 1.6)
  target.x = left + r * 0.8 + spanX * (0.5 + 0.5 * Math.sin(t * 0.42))
  target.y = top + box.height * (0.5 + 0.32 * Math.sin(t * 0.84 + 0.6))
  target.r = r
}

function loop(now: number) {
  frame = requestAnimationFrame(loop)
  if (!following) autopilot(now)
  const k = following ? 0.16 : 0.06
  cur.x += (target.x - cur.x) * k
  cur.y += (target.y - cur.y) * k
  cur.r += (target.r - cur.r) * 0.08
  paint()
}

function move(e: PointerEvent) {
  if (e.pointerType !== 'mouse' || !root.value) return
  const box = root.value.getBoundingClientRect()
  target.x = e.clientX - box.left
  target.y = e.clientY - box.top
  target.r = radius(box.width)
  following = true
}

function leave() {
  following = false
}

onMounted(() => {
  const el = root.value
  if (!el) return
  pointer.value = canHover()
  cur.x = el.clientWidth * 0.62
  cur.y = el.clientHeight * 0.42
  if (reducedMotion() || typeof IntersectionObserver === 'undefined') {
    cur.r = radius(el.clientWidth)
    paint()
    return
  }
  start = performance.now()
  io = new IntersectionObserver(([e]) => {
    if (e?.isIntersecting && !frame) frame = requestAnimationFrame(loop)
    if (!e?.isIntersecting) {
      cancelAnimationFrame(frame)
      frame = 0
    }
  })
  io.observe(el)
})

onBeforeUnmount(() => {
  io?.disconnect()
  cancelAnimationFrame(frame)
})
</script>

<template>
  <section ref="root" class="hero" @pointermove="move" @pointerleave="leave">
    <div class="layer surface">
      <div class="wrap inner">
        <p class="label">{{ hero.label }}</p>
        <h1 ref="title" class="title">
          <template v-for="(w, i) in words" :key="i">
            <span class="rise" :style="{ '--d': i }"
              ><span :class="w.voice">{{ w.text }}</span></span
            >{{ i < words.length - 1 ? ' ' : '' }}
          </template>
        </h1>
        <div class="foot">
          <p class="lead">{{ hero.lead }}</p>
          <div class="actions">
            <RouterLink to="/contatti" class="btn btn-primary">
              {{ hero.primary }} <span class="arrow" aria-hidden="true">→</span>
            </RouterLink>
            <RouterLink to="/servizi" class="btn btn-ghost">{{ hero.secondary }}</RouterLink>
          </div>
        </div>
      </div>
    </div>

    <div class="layer blueprint" aria-hidden="true">
      <div class="wrap inner">
        <p class="label">{{ hero.label }}</p>
        <div class="title">
          <template v-for="(w, i) in words" :key="i">
            <span class="rise" :style="{ '--d': i }"
              ><span :class="w.voice">{{ w.text }}</span></span
            >{{ i < words.length - 1 ? ' ' : '' }}
          </template>
        </div>
        <div class="foot">
          <p class="lead code">
            <span class="k">const</span> racconto = <span class="s">"{{ hero.lead }}"</span>
          </p>
          <div class="actions">
            <span class="btn ph">{{ hero.primary }} <span class="arrow">→</span></span>
            <span class="btn ph">{{ hero.secondary }}</span>
          </div>
        </div>
        <span v-for="(t, i) in lens.tags" :key="t" class="tag" :class="`t${i}`">{{ t }}</span>
      </div>
    </div>

    <div class="ring" aria-hidden="true">
      <span class="ring-label">{{ lens.ring }} · <span ref="coords"></span></span>
    </div>

    <div class="wrap meta">
      <p class="hint">{{ pointer ? lens.hintPointer : lens.hintTouch }}</p>
      <span class="scroll" aria-hidden="true">{{ hero.scroll }}</span>
    </div>
  </section>
</template>

<style scoped>
.hero {
  --x: 60%;
  --y: 40%;
  --r: 0px;
  position: relative;
  isolation: isolate;
  overflow: hidden;
  background: var(--ottanio-900);
}

.layer {
  position: relative;
}

.surface {
  background: linear-gradient(transparent 78%, var(--ottanio-900));
}

.surface::before,
.surface::after {
  content: '';
  position: absolute;
  z-index: -1;
  border-radius: 50%;
  filter: blur(80px);
  pointer-events: none;
}

.surface::before {
  top: -20%;
  right: -10%;
  width: 70vmax;
  height: 70vmax;
  background: radial-gradient(circle, var(--ottanio) 0%, transparent 62%);
  animation: drift 22s ease-in-out infinite alternate;
}

.surface::after {
  bottom: -30%;
  left: -15%;
  width: 50vmax;
  height: 50vmax;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--magenta) 38%, transparent) 0%,
    transparent 60%
  );
  animation: drift 28s ease-in-out -8s infinite alternate-reverse;
}

@keyframes drift {
  to {
    transform: translate(-8vw, 6vh) scale(1.15);
  }
}

.inner {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: clamp(20px, 3vh, 32px);
  min-height: 100svh;
  padding-top: calc(var(--header) + clamp(32px, 9vh, 110px));
  padding-bottom: clamp(88px, 12vh, 120px);
}

.title {
  max-width: 13ch;
  font: 700 clamp(3rem, 9.2vw, 8.8rem) / 0.94 var(--font-heading);
  letter-spacing: -0.045em;
  text-wrap: balance;
}

.title .rise {
  display: inline-block;
  vertical-align: top;
}

.title .serif {
  padding-right: 0.06em;
  color: var(--magenta-light);
  font-size: 1.14em;
  line-height: 0.8;
}

.title .mono {
  color: var(--cyan-light);
  font-size: 0.86em;
  font-weight: 600;
  letter-spacing: -0.08em;
}

.foot {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  justify-content: space-between;
  gap: 28px 48px;
  margin-top: auto;
}

.foot .lead {
  max-width: 46ch;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

/* The layer under the lens: same layout, drawn as a blueprint. */
.blueprint {
  position: absolute;
  inset: 0;
  z-index: 2;
  background:
    linear-gradient(color-mix(in srgb, var(--cyan) 14%, transparent) 1px, transparent 1px) 0 0 /
      48px 48px,
    linear-gradient(90deg, color-mix(in srgb, var(--cyan) 14%, transparent) 1px, transparent 1px) 0
      0 / 48px 48px,
    var(--ottanio-950);
  pointer-events: none;
  mask-image: radial-gradient(
    circle at var(--x) var(--y),
    #000 calc(var(--r) - 1px),
    transparent var(--r)
  );
}

.blueprint .label {
  outline: 1px dashed color-mix(in srgb, var(--cyan-light) 45%, transparent);
  outline-offset: 6px;
  width: fit-content;
}

.blueprint .title {
  color: transparent;
  -webkit-text-stroke: 1px var(--cyan-light);
  background: linear-gradient(
      transparent calc(100% - 1px),
      color-mix(in srgb, var(--magenta-light) 55%, transparent) 0
    )
    0 0 / 100% 0.94em;
}

.blueprint .title .rise > span {
  outline: 1px dashed color-mix(in srgb, var(--cyan-light) 35%, transparent);
}

.blueprint .title .serif,
.blueprint .title .mono {
  color: transparent;
}

.blueprint .title .serif {
  -webkit-text-stroke-color: var(--magenta-light);
}

.code {
  color: var(--on-dark);
  font: 400 0.86rem/1.7 var(--font-mono);
}

.code .k {
  color: var(--magenta-light);
}

.code .s {
  color: var(--cyan-light);
}

.ph {
  border: 1.5px dashed color-mix(in srgb, var(--cyan-light) 60%, transparent);
  color: var(--cyan-light);
  font-family: var(--font-mono);
  font-weight: 400;
  font-size: 0.9rem;
}

.tag {
  position: absolute;
  padding: 4px 10px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--cyan) 18%, var(--ottanio-950));
  color: var(--cyan-light);
  font: 500 0.74rem/1.3 var(--font-mono);
  white-space: nowrap;
}

.tag.t1,
.tag.t4 {
  background: color-mix(in srgb, var(--magenta) 30%, var(--ottanio-950));
  color: var(--magenta-light);
}

.t0 {
  top: calc(var(--header) + 4vh);
  left: 34%;
}

.t1 {
  top: 34%;
  left: 52%;
}

.t2 {
  top: 50%;
  left: 8%;
}

.t3 {
  top: 26%;
  right: 6%;
}

.t4 {
  top: 60%;
  right: 12%;
}

.t5 {
  bottom: 30%;
  left: 40%;
}

.ring {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 3;
  width: calc(var(--r) * 2);
  height: calc(var(--r) * 2);
  border: 1px solid color-mix(in srgb, var(--cyan-light) 70%, transparent);
  border-radius: 50%;
  transform: translate(calc(var(--x) - var(--r)), calc(var(--y) - var(--r)));
  pointer-events: none;
  box-shadow:
    0 0 0 6px color-mix(in srgb, var(--cyan-light) 8%, transparent),
    0 30px 80px -20px rgb(0 0 0 / 60%);
}

.ring-label {
  position: absolute;
  top: 100%;
  left: 50%;
  margin-top: 12px;
  padding: 4px 10px;
  border-radius: var(--pill);
  background: var(--cyan-light);
  color: var(--ottanio-950);
  font: 600 0.7rem/1.3 var(--font-mono);
  white-space: nowrap;
  transform: translateX(-50%);
}

.meta {
  position: absolute;
  inset: auto 0 28px;
  z-index: 4;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  pointer-events: none;
}

.hint {
  color: var(--on-dark);
  font: 400 0.78rem/1.4 var(--font-mono);
}

.scroll {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  color: var(--on-dark);
  font: 500 0.72rem/1 var(--font-mono);
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

.scroll::after {
  content: '';
  width: 1px;
  height: 36px;
  background: linear-gradient(var(--cyan-light), transparent);
  animation: drip 2.2s var(--ease-out) infinite;
  transform-origin: top;
}

@keyframes drip {
  0% {
    transform: scaleY(0);
  }

  60% {
    transform: scaleY(1);
    opacity: 1;
  }

  100% {
    opacity: 0;
  }
}

@media (max-width: 760px) {
  .ring-label {
    display: none;
  }

  .title {
    font-size: clamp(2.7rem, 13vw, 4.4rem);
  }

  .tag.t0,
  .tag.t5 {
    display: none;
  }

  .actions .btn {
    flex: 1 1 auto;
  }

  .scroll {
    display: none;
  }
}
</style>
