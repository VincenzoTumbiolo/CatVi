<script setup lang="ts">
import { reactive, ref } from 'vue'
import { site } from '#site'
import { contact } from '@/content/site'
import { contactMailto } from '@/contact'
import PageHero from '@/components/PageHero.vue'

const form = reactive({ name: '', email: '', business: '', needs: [] as string[], message: '' })
const sent = ref(false)

function submit() {
  window.location.href = contactMailto(form)
  sent.value = true
}
</script>

<template>
  <PageHero eyebrow="Contatti" :title="contact.title" :lead="contact.lead" />

  <section class="section contact">
    <div class="wrap grid">
      <form class="card form" @submit.prevent="submit">
        <div class="row">
          <label>
            Nome e cognome
            <input v-model.trim="form.name" required autocomplete="name" />
          </label>
          <label>
            Email
            <input v-model.trim="form.email" type="email" required autocomplete="email" />
          </label>
        </div>
        <label>
          <span>Attività o ente <span class="optional">(facoltativo)</span></span>
          <input v-model.trim="form.business" autocomplete="organization" />
        </label>
        <fieldset>
          <legend>Di cosa hai bisogno?</legend>
          <label v-for="n in contact.needs" :key="n" class="chip">
            <input v-model="form.needs" type="checkbox" :value="n" />
            <span>{{ n }}</span>
          </label>
        </fieldset>
        <label>
          Raccontaci il tuo progetto
          <textarea v-model.trim="form.message" required rows="6"></textarea>
        </label>
        <button class="btn btn-primary" type="submit">Prepara l’email</button>
        <p v-if="sent" class="sent" role="status">{{ contact.sent }}</p>
      </form>

      <aside class="side">
        <div class="card info">
          <h2>Scrivici direttamente</h2>
          <a :href="`mailto:${site.email}`" class="mail">{{ site.email }}</a>
        </div>
        <div class="card info">
          <h2>Dove lavoriamo</h2>
          <p>{{ site.area }}</p>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.contact {
  padding-top: 0;
}

.grid {
  display: grid;
  grid-template-columns: 1.6fr 1fr;
  align-items: start;
  gap: 24px;
}

.form {
  display: grid;
  gap: 20px;
  padding: clamp(24px, 4vw, 40px);
}

.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

label {
  display: grid;
  gap: 8px;
  font-weight: 600;
  font-size: 0.95rem;
}

.optional {
  color: var(--muted);
  font-weight: 400;
}

input:not([type='checkbox']),
textarea {
  width: 100%;
  padding: 14px 16px;
  border: 1.5px solid var(--line);
  border-radius: var(--radius-sm);
  background: var(--paper);
  color: var(--ink);
  font: 400 1rem/1.5 var(--font-body);
}

input:focus,
textarea:focus {
  border-color: var(--cyan);
  outline: none;
  box-shadow: 0 0 0 4px var(--cyan-soft);
}

textarea {
  resize: vertical;
}

fieldset {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 0;
  padding: 0;
  border: 0;
}

legend {
  margin-bottom: 10px;
  font-weight: 600;
  font-size: 0.95rem;
}

.chip {
  position: relative;
  display: inline-flex;
  font-weight: 500;
}

.chip input {
  position: absolute;
  opacity: 0;
}

.chip span {
  padding: 10px 16px;
  border: 1.5px solid var(--line);
  border-radius: var(--pill);
  cursor: pointer;
}

.chip input:checked + span {
  border-color: var(--petrol);
  background: var(--petrol);
  color: #fff;
}

.chip input:focus-visible + span {
  outline: 3px solid var(--cyan);
  outline-offset: 2px;
}

.form .btn {
  justify-self: start;
}

.sent {
  color: var(--petrol);
  font-weight: 600;
}

.side {
  display: grid;
  gap: 24px;
}

.info {
  display: grid;
  gap: 10px;
  padding: 28px;
}

.info h2 {
  font-size: 1.2rem;
}

.info p {
  color: var(--muted);
}

.mail {
  font-weight: 600;
  overflow-wrap: anywhere;
}

@media (max-width: 860px) {
  .grid,
  .row {
    grid-template-columns: 1fr;
  }
}
</style>
