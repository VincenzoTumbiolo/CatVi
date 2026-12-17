<script setup lang="ts">
import { site } from '#site'
import PageHero from '@/components/PageHero.vue'
</script>

<template>
  <PageHero label="Privacy" title="Come trattiamo i tuoi dati" />
  <section class="section paper text">
    <div class="wrap prose">
      <p>
        Questo sito non usa cookie di profilazione, non raccoglie statistiche sulle visite e non
        carica contenuti da altri siti: font e immagini sono serviti dal sito stesso.
      </p>
      <h2>Quando ci scrivi</h2>
      <p>
        Il modulo dei contatti non invia nulla da solo: prepara un’email nel tuo programma di posta,
        che decidi tu se spedire. Usiamo i dati che ci mandi (nome, email, attività e messaggio)
        solo per risponderti e, se lo chiedi, per preparare un preventivo. Non li cediamo a nessuno.
      </p>
      <h2>I tuoi diritti</h2>
      <p>
        Puoi chiederci in qualsiasi momento di vedere, correggere o cancellare i tuoi dati scrivendo
        a <a :href="`mailto:${site.email}`">{{ site.email }}</a>.
      </p>
      <p class="note">Testo provvisorio, da completare con i dati del titolare.</p>
    </div>
  </section>
</template>

<style scoped>
.prose {
  display: grid;
  gap: 18px;
  max-width: 760px;
  margin-inline: 0;
}

.prose h2 {
  margin-top: 24px;
  font-size: clamp(1.6rem, 3vw, 2.2rem);
}

.prose a {
  color: var(--ottanio);
}

.prose p {
  color: var(--muted);
}

.note {
  font-style: italic;
}
</style>
