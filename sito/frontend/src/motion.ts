import { onBeforeUnmount, onMounted, ref, type Directive, type Ref } from 'vue'

export const reducedMotion = () =>
  typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches

export const canHover = () =>
  typeof matchMedia === 'function' && matchMedia('(hover: hover) and (pointer: fine)').matches

let observer: IntersectionObserver | undefined

function revealObserver(): IntersectionObserver | undefined {
  if (typeof IntersectionObserver === 'undefined') return undefined
  observer ??= new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (!e.isIntersecting) continue
        e.target.classList.add('in')
        observer?.unobserve(e.target)
      }
    },
    { rootMargin: '0px 0px -12% 0px' },
  )
  return observer
}

// v-reveal="delayIndex": fades the element in the first time it enters the viewport.
export const vReveal: Directive<HTMLElement, number | undefined> = {
  mounted(el, { value }) {
    el.dataset.reveal = ''
    if (value) el.style.setProperty('--d', String(value))
    const io = revealObserver()
    if (io) io.observe(el)
    else el.classList.add('in')
  },
  unmounted(el) {
    observer?.unobserve(el)
  },
}

// How far the page has scrolled through el: 0 when its top reaches the top of the viewport, 1
// when its bottom reaches the bottom.
export function useScrollProgress(el: Ref<HTMLElement | null>): Ref<number> {
  const progress = ref(0)
  let frame = 0
  const measure = () => {
    frame = 0
    if (!el.value) return
    const r = el.value.getBoundingClientRect()
    const range = r.height - window.innerHeight
    const p = range > 0 ? -r.top / range : r.top < 0 ? 1 : 0
    progress.value = Math.min(1, Math.max(0, p))
  }
  const schedule = () => {
    if (!frame) frame = requestAnimationFrame(measure)
  }
  onMounted(() => {
    measure()
    window.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
  })
  onBeforeUnmount(() => {
    cancelAnimationFrame(frame)
    window.removeEventListener('scroll', schedule)
    window.removeEventListener('resize', schedule)
  })
  return progress
}

const glyphs = '<>/{}[]=+*#01_'

// v-scramble: the text decodes from random glyphs the first time it enters the viewport.
export const vScramble: Directive<HTMLElement> = {
  mounted(el) {
    const text = el.textContent ?? ''
    if (reducedMotion() || typeof IntersectionObserver === 'undefined' || !text.trim()) return
    const io = new IntersectionObserver(([e]) => {
      if (!e?.isIntersecting) return
      io.disconnect()
      const start = performance.now()
      const tick = (now: number) => {
        const shown = Math.floor((now - start) / 28)
        el.textContent = [...text]
          .map((c, i) =>
            i < shown || c === ' ' ? c : glyphs[Math.floor(Math.random() * glyphs.length)],
          )
          .join('')
        if (shown < text.length) requestAnimationFrame(tick)
      }
      requestAnimationFrame(tick)
    })
    io.observe(el)
  },
}
