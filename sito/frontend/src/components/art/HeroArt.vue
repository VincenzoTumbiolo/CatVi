<template>
  <svg
    viewBox="0 0 520 480"
    role="img"
    aria-label="Una foto, una finestra di codice e un video sulle forme della palette CatVi"
  >
    <g transform="rotate(-10 260 240)">
      <rect x="40" y="80" width="120" height="330" rx="60" fill="#009cbb" />
      <rect x="200" y="30" width="120" height="330" rx="60" fill="#045c66" />
      <rect x="360" y="110" width="120" height="330" rx="60" fill="#9e1f70" />
    </g>

    <g class="float-a">
      <rect x="252" y="62" width="240" height="172" rx="20" fill="#161e20" />
      <circle cx="276" cy="86" r="6" fill="#9e1f70" />
      <circle cx="296" cy="86" r="6" fill="#009cbb" />
      <circle cx="316" cy="86" r="6" fill="#008c95" />
      <rect x="276" y="114" width="70" height="10" rx="5" fill="#009cbb" />
      <rect x="354" y="114" width="90" height="10" rx="5" fill="#ffffff" opacity="0.35" />
      <rect x="296" y="136" width="110" height="10" rx="5" fill="#008c95" />
      <rect x="296" y="158" width="60" height="10" rx="5" fill="#9e1f70" />
      <rect x="364" y="158" width="80" height="10" rx="5" fill="#ffffff" opacity="0.35" />
      <rect x="276" y="180" width="130" height="10" rx="5" fill="#009cbb" />
      <rect x="276" y="202" width="50" height="10" rx="5" fill="#ffffff" opacity="0.35" />
    </g>

    <g class="float-b">
      <rect x="34" y="234" width="252" height="196" rx="20" fill="#ffffff" />
      <rect x="50" y="250" width="220" height="132" rx="12" fill="#dff1f4" />
      <circle cx="226" cy="284" r="16" fill="#9e1f70" />
      <path d="M50 382 L118 312 L160 350 L196 320 L270 382 Z" fill="#008c95" />
      <path d="M50 382 L118 312 L150 345 L96 382 Z" fill="#045c66" />
      <path
        d="M62 266 v-8 h12 M246 258 h12 v8 M62 366 v8 h12 M258 366 v8 h-12"
        stroke="#ffffff"
        stroke-width="4"
        stroke-linecap="round"
        fill="none"
      />
      <rect x="50" y="396" width="120" height="10" rx="5" fill="#161e20" opacity="0.8" />
      <rect x="50" y="414" width="80" height="8" rx="4" fill="#161e20" opacity="0.25" />
    </g>

    <g class="float-a">
      <circle cx="420" cy="340" r="46" fill="#ffffff" />
      <path d="M408 318 L442 340 L408 362 Z" fill="#9e1f70" />
    </g>

    <path d="M112 36 l7 17 l17 7 l-17 7 l-7 17 l-7 -17 l-17 -7 l17 -7 Z" fill="#009cbb" />
  </svg>
</template>

<style scoped>
.float-a {
  animation: float 7s ease-in-out infinite;
}

.float-b {
  animation: float 8s ease-in-out -3s infinite;
}

@keyframes float {
  50% {
    transform: translateY(-8px);
  }
}
</style>
