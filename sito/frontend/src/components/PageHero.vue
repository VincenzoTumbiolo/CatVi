<script setup lang="ts">
defineProps<{ eyebrow: string; title: string; lead?: string }>()
</script>

<template>
  <section class="page-hero">
    <div class="wrap">
      <p class="eyebrow">{{ eyebrow }}</p>
      <h1>{{ title }}</h1>
      <p v-if="lead" class="lead">{{ lead }}</p>
    </div>
  </section>
</template>

<style scoped>
.page-hero {
  padding-block: clamp(56px, 9vw, 112px) clamp(32px, 5vw, 56px);
}

h1 {
  max-width: 18ch;
  font-size: clamp(2.2rem, 5.2vw, 4rem);
}

.lead {
  margin-top: 24px;
}
</style>
