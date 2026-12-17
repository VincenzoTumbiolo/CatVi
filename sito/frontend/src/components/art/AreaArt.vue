<script setup lang="ts">
import type { AreaId } from '@/content/site'

defineProps<{ kind: AreaId }>()
</script>

<template>
  <svg viewBox="0 0 96 96" aria-hidden="true">
    <rect width="96" height="96" rx="28" fill="#e3f2f5" />
    <g v-if="kind === 'racconto'">
      <rect x="30" y="22" width="20" height="12" rx="4" fill="#045c66" />
      <rect x="16" y="30" width="64" height="46" rx="12" fill="#045c66" />
      <circle cx="48" cy="53" r="15" fill="#ffffff" />
      <circle cx="48" cy="53" r="8" fill="#9e1f70" />
      <circle cx="69" cy="40" r="3" fill="#009cbb" />
    </g>
    <g v-else-if="kind === 'strumenti'">
      <rect x="14" y="18" width="68" height="60" rx="12" fill="#161e20" />
      <circle cx="26" cy="29" r="3.5" fill="#9e1f70" />
      <circle cx="37" cy="29" r="3.5" fill="#009cbb" />
      <circle cx="48" cy="29" r="3.5" fill="#008c95" />
      <path
        d="M36 48 l-9 9 l9 9 M60 48 l9 9 l-9 9"
        stroke="#009cbb"
        stroke-width="5"
        stroke-linecap="round"
        stroke-linejoin="round"
        fill="none"
      />
      <path d="M53 45 l-10 24" stroke="#9e1f70" stroke-width="5" stroke-linecap="round" />
    </g>
    <g v-else>
      <rect
        x="22"
        y="14"
        width="24"
        height="68"
        rx="12"
        fill="#009cbb"
        transform="rotate(-20 34 48)"
      />
      <rect
        x="50"
        y="14"
        width="24"
        height="68"
        rx="12"
        fill="#9e1f70"
        transform="rotate(20 62 48)"
        opacity="0.92"
      />
      <circle cx="48" cy="48" r="8" fill="#ffffff" />
    </g>
  </svg>
</template>
