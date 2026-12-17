<script setup lang="ts">
import { reactive, ref } from 'vue'
import { site } from '#site'
import { contact } from '@/content/site'
import { contactMailto } from '@/contact'
import PageHero from '@/components/PageHero.vue'

const form = reactive({ name: '', email: '', business: '', needs: [] as string[], message: '' })
const sent = ref(false)
const l = contact.letter

function submit() {
  window.location.href = contactMailto(form)
  sent.value = true
}
</script>

<template>
  <PageHero :label="contact.label" :title="contact.title" :lead="contact.lead" />

  <section class="section paper contact">
    <div class="wrap">
      <form class="letter" @submit.prevent="submit">
        <p class="line">
          {{ l.hello }}
          <label class="field">
            <span class="sr-only">Nome e cognome</span>
            <input v-model.trim="form.name" required autocomplete="name" :placeholder="l.name" />
          </label>
          {{ l.from }}
          <label class="field">
            <span class="sr-only">Attività o ente (facoltativo)</span>
            <input
              v-model.trim="form.business"
              autocomplete="organization"
              :placeholder="l.business"
            /> </label
          ><span class="dot">.</span>
        </p>

        <fieldset class="line">
          <legend>{{ l.need }}</legend>
          <label v-for="n in contact.needs" :key="n" class="pick">
            <input v-model="form.needs" type="checkbox" :value="n" />
            <span>{{ n }}</span>
          </label>
        </fieldset>

        <p class="line">
          {{ l.write }}
          <label class="field">
            <span class="sr-only">Email</span>
            <input
              v-model.trim="form.email"
              type="email"
              required
              autocomplete="email"
              :placeholder="l.email"
            /> </label
          ><span class="dot">.</span>
        </p>

        <label class="line story">
          <span>{{ l.project }}</span>
          <textarea
            v-model.trim="form.message"
            required
            rows="5"
            :placeholder="l.message"
          ></textarea>
        </label>

        <div class="send">
          <button class="btn btn-primary" type="submit">
            {{ contact.submit }} <span class="arrow" aria-hidden="true">→</span>
          </button>
          <p v-if="sent" class="sent" role="status">{{ contact.sent }}</p>
        </div>
      </form>

      <div class="info">
        <div>
          <h2 class="label">{{ contact.direct }}</h2>
          <a :href="`mailto:${site.email}`" class="mail">{{ site.email }}</a>
        </div>
        <div>
          <h2 class="label">{{ contact.where }}</h2>
          <p>{{ site.area }}</p>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.contact {
  padding-top: clamp(64px, 8vw, 112px);
}

.letter {
  display: grid;
  gap: clamp(28px, 4vw, 44px);
  max-width: 1080px;
}

.line {
  margin: 0;
  padding: 0;
  border: 0;
  font: 600 clamp(1.5rem, 3.4vw, 2.8rem) / 1.5 var(--font-heading);
  letter-spacing: -0.03em;
}

.field {
  display: inline-block;
}

.field input,
textarea {
  border: 0;
  background: transparent;
  color: var(--ottanio);
  font: inherit;
  letter-spacing: inherit;
}

.field input {
  field-sizing: content;
  min-width: 8ch;
  max-width: 100%;
  width: 14ch;
  padding: 0 4px;
  border-bottom: 2px solid var(--line);
  transition: border-color 0.3s var(--ease);
}

@supports (field-sizing: content) {
  .field input {
    width: auto;
  }
}

.field input::placeholder,
textarea::placeholder {
  color: color-mix(in srgb, var(--ink) 38%, transparent);
  font-family: var(--font-serif);
  font-style: italic;
  font-weight: 400;
}

.field input:focus,
textarea:focus {
  outline: none;
  border-color: var(--magenta);
}

legend {
  float: left;
  margin-right: 0.3em;
}

fieldset {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.pick {
  position: relative;
  display: inline-flex;
}

.pick input {
  position: absolute;
  opacity: 0;
}

.pick span {
  padding: 8px 18px;
  border: 1.5px solid var(--line);
  border-radius: var(--pill);
  font: 500 clamp(0.95rem, 1.4vw, 1.1rem) / 1.3 var(--font-mono);
  letter-spacing: -0.02em;
  cursor: pointer;
  transition:
    background-color 0.3s var(--ease),
    border-color 0.3s var(--ease),
    color 0.3s var(--ease);
}

.pick span:hover {
  border-color: var(--ottanio);
}

.pick input:checked + span {
  border-color: var(--ottanio);
  background: var(--ottanio);
  color: #fff;
}

.pick input:focus-visible + span {
  outline: 3px solid var(--magenta);
  outline-offset: 2px;
}

.story {
  display: grid;
  gap: 12px;
}

textarea {
  width: 100%;
  padding: 18px 20px;
  border: 2px solid var(--line);
  border-radius: var(--radius-sm);
  font: 400 1.1rem/1.6 var(--font-body);
  letter-spacing: 0;
  resize: vertical;
  transition: border-color 0.3s var(--ease);
}

.send {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 20px;
}

.sent {
  color: var(--ottanio);
  font-weight: 600;
}

.info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
  margin-top: clamp(64px, 9vw, 120px);
  padding-top: 32px;
  border-top: 1px solid var(--line);
}

.info > div {
  display: grid;
  gap: 12px;
}

.info h2 {
  font-size: 0.78rem;
}

.mail,
.info p {
  font: 600 clamp(1.1rem, 2vw, 1.5rem) / 1.3 var(--font-heading);
  overflow-wrap: anywhere;
}

.mail {
  color: var(--ottanio);
}

.mail:hover {
  color: var(--magenta);
}

@media (max-width: 700px) {
  .field,
  .field input {
    display: block;
    width: 100%;
  }

  .dot {
    display: none;
  }

  legend {
    float: none;
    margin-bottom: 8px;
  }

  .info {
    grid-template-columns: 1fr;
  }
}
</style>
