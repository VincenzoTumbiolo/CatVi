<template>
  <section class="nf">
    <div class="wrap box">
      <p class="label">Errore 404</p>
      <p class="code" aria-hidden="true">
        <span class="serif">4</span><span class="mono">0</span><span class="serif">4</span>
      </p>
      <h1>Questa pagina non c’è</h1>
      <p class="lead">Forse il link è cambiato. Riparti dalla home o scrivici.</p>
      <div class="actions">
        <RouterLink to="/" class="btn btn-primary">
          Torna alla home <span class="arrow" aria-hidden="true">→</span>
        </RouterLink>
        <RouterLink to="/contatti" class="btn btn-ghost">Contatti</RouterLink>
      </div>
    </div>
  </section>
</template>

<style scoped>
.nf {
  display: flex;
  align-items: center;
  min-height: 100svh;
  padding-block: calc(var(--header) + 40px) 80px;
}

.box {
  display: grid;
  justify-items: start;
  gap: 24px;
}

.code {
  font-size: clamp(7rem, 24vw, 18rem);
  line-height: 0.85;
}

.code .serif {
  color: var(--magenta-light);
}

.code .mono {
  color: var(--cyan-light);
  font-size: 0.82em;
  animation: blink 1.4s steps(2) infinite;
}

@keyframes blink {
  50% {
    opacity: 0.25;
  }
}

h1 {
  font-size: clamp(2rem, 4.4vw, 3.4rem);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
</style>
