<script setup lang="ts">
import type { CoverKind } from '@/content/site'

defineProps<{ kind: CoverKind }>()

const background: Record<CoverKind, string> = {
  hub: '#045c66',
  web: '#009cbb',
  portal: '#008c95',
  photo: '#9e1f70',
  video: '#161e20',
}
</script>

<template>
  <svg viewBox="0 0 400 250" aria-hidden="true" preserveAspectRatio="xMidYMid slice">
    <rect width="400" height="250" :fill="background[kind]" />
    <rect x="330" y="-40" width="60" height="180" rx="30" fill="#ffffff" opacity="0.12" />
    <rect x="-20" y="150" width="60" height="160" rx="30" fill="#ffffff" opacity="0.12" />

    <g v-if="kind === 'hub'">
      <rect x="80" y="40" width="240" height="170" rx="16" fill="#ffffff" />
      <rect x="100" y="58" width="90" height="12" rx="6" fill="#161e20" />
      <g v-for="row in 4" :key="row">
        <rect
          v-for="col in 5"
          :key="col"
          :x="100 + (col - 1) * 42"
          :y="82 + (row - 1) * 30"
          width="34"
          height="22"
          rx="6"
          :fill="(row + col) % 5 === 0 ? '#9e1f70' : (row * col) % 3 === 0 ? '#009cbb' : '#e3f2f5'"
        />
      </g>
    </g>

    <g v-else-if="kind === 'web'">
      <rect x="70" y="36" width="260" height="180" rx="16" fill="#ffffff" />
      <circle cx="90" cy="54" r="5" fill="#9e1f70" />
      <circle cx="106" cy="54" r="5" fill="#009cbb" />
      <circle cx="122" cy="54" r="5" fill="#008c95" />
      <rect x="90" y="76" width="140" height="16" rx="8" fill="#161e20" />
      <rect x="90" y="100" width="180" height="10" rx="5" fill="#161e20" opacity="0.25" />
      <rect x="90" y="116" width="150" height="10" rx="5" fill="#161e20" opacity="0.25" />
      <rect x="90" y="140" width="80" height="26" rx="13" fill="#9e1f70" />
      <rect x="90" y="180" width="220" height="20" rx="8" fill="#e3f2f5" />
    </g>

    <g v-else-if="kind === 'portal'">
      <rect
        v-for="i in 3"
        :key="i"
        :x="54 + (i - 1) * 102"
        y="56"
        width="88"
        height="140"
        rx="14"
        fill="#ffffff"
      />
      <rect
        v-for="i in 3"
        :key="`t${i}`"
        :x="54 + (i - 1) * 102"
        y="56"
        width="88"
        height="52"
        rx="14"
        :fill="['#9e1f70', '#009cbb', '#045c66'][i - 1]"
      />
      <rect
        v-for="i in 3"
        :key="`l${i}`"
        :x="66 + (i - 1) * 102"
        y="124"
        width="60"
        height="10"
        rx="5"
        fill="#161e20"
        opacity="0.7"
      />
      <rect
        v-for="i in 3"
        :key="`m${i}`"
        :x="66 + (i - 1) * 102"
        y="144"
        width="44"
        height="8"
        rx="4"
        fill="#161e20"
        opacity="0.25"
      />
    </g>

    <g v-else-if="kind === 'photo'">
      <path
        d="M110 70 v-20 h30 M260 50 h30 v20 M110 180 v20 h30 M290 180 v20 h-30"
        stroke="#ffffff"
        stroke-width="6"
        stroke-linecap="round"
        fill="none"
      />
      <circle cx="244" cy="96" r="18" fill="#ffffff" />
      <path d="M128 184 L180 120 L214 158 L240 134 L276 184 Z" fill="#ffffff" opacity="0.85" />
    </g>

    <g v-else>
      <circle cx="200" cy="112" r="44" fill="#9e1f70" />
      <path d="M188 90 L222 112 L188 134 Z" fill="#ffffff" />
      <rect x="80" y="190" width="240" height="8" rx="4" fill="#ffffff" opacity="0.25" />
      <rect x="80" y="190" width="96" height="8" rx="4" fill="#009cbb" />
      <circle cx="176" cy="194" r="9" fill="#ffffff" />
    </g>
  </svg>
</template>
