<template>
  <section class="section">
    <div class="wrap box">
      <p class="eyebrow">Errore 404</p>
      <h1>Questa pagina non c’è</h1>
      <p class="lead">Forse il link è cambiato. Riparti dalla home o scrivici.</p>
      <div class="actions">
        <RouterLink to="/" class="btn btn-primary">Torna alla home</RouterLink>
        <RouterLink to="/contatti" class="btn btn-ghost">Contatti</RouterLink>
      </div>
    </div>
  </section>
</template>

<style scoped>
.box {
  display: grid;
  justify-items: start;
  gap: 20px;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
</style>
