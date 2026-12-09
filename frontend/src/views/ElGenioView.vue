<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { fechaHora } from '@/utils/formato'
import type { Sorteo } from '@/types'

interface Patron { etiqueta: string; valor: string }
interface Prediccion {
  sorteo_id: number
  numeros: number[]
  patrones: Patron[]
  generado_en: string
  mensaje: string
}

const sorteos = ref<Sorteo[]>([])
const sorteoId = ref<number | null>(null)
const prediccion = ref<Prediccion | null>(null)
const cargando = ref(false)
const error = ref('')

const sorteoSeleccionado = computed(() => sorteos.value.find((s) => s.id === sorteoId.value) ?? null)

async function cargarSorteos() {
  try {
    const { data } = await api.get<Sorteo[]>('/sorteos/proximos')
    sorteos.value = data
    if (data.length > 0) sorteoId.value = data[0].id
  } catch {
    error.value = 'No se pudieron cargar los sorteos próximos.'
  }
}

async function pedirPrediccion() {
  if (!sorteoId.value || cargando.value) return
  cargando.value = true
  error.value = ''
  try {
    const { data } = await api.post<Prediccion>('/predicciones', { sorteo_id: sorteoId.value })
    prediccion.value = data
  } catch (e: any) {
    error.value = e?.response?.data?.error ?? 'No se pudo pedir la predicción.'
  } finally {
    cargando.value = false
  }
}

onMounted(cargarSorteos)
</script>

<template>
  <div class="genio-page">
    <div class="genio-astro" aria-hidden="true">
      <span v-for="i in 22" :key="i" :style="{ left: `${(i * 37) % 100}%`, top: `${(i * 61) % 100}%`, animationDelay: `${(i % 7) * 0.4}s` }" />
    </div>

    <section class="genio-hero">
      <div class="genio-luna" aria-hidden="true">✦</div>
      <p class="eyebrow">Consulta del más allá</p>
      <h1>El Genio</h1>
      <p class="genio-sub">
        Le pides a la voz ilimitada una lectura del próximo sorteo. El genio compara el
        pulso de los sorteos ya calificados y devuelve una jugada con sabor a destino.
        <span class="genio-frase">«Que la estadística sea tu brújula y el más allá, tu intención.»</span>
      </p>

      <div class="genio-consulta">
        <label class="campo">
          <span>Sorteo consultado</span>
          <select v-model.number="sorteoId">
            <option v-for="s in sorteos" :key="s.id" :value="s.id">
              {{ s.loteria?.nombre ?? 'Sorteo' }} · {{ fechaHora(s.fecha) }}
            </option>
          </select>
        </label>
        <button class="btn btn-primary genio-btn" :disabled="!sorteoId || cargando" @click="pedirPrediccion">
          {{ cargando ? 'El genio está pensando…' : 'Pedir predicción' }}
        </button>
      </div>

      <p v-if="error" class="error genio-error">{{ error }}</p>
    </section>

    <section v-if="cargando && !prediccion" class="genio-escuchando" aria-live="polite">
      <div class="genio-circulo" aria-hidden="true">
        <span></span>
        <span></span>
      </div>
      <p>El genio escucha…</p>
      <p class="hint">Reconciliando el historial de los sorteos calificados con la intención de tu consulta.</p>
    </section>

    <section v-else-if="prediccion" class="genio-resultado" aria-live="polite">
      <div class="genio-resultado-head">
        <div>
          <p class="eyebrow">Lectura del genio</p>
          <h2>{{ sorteoSeleccionado?.loteria?.nombre ?? 'Sorteo' }}</h2>
        </div>
        <span class="badge">Consulta de {{ fechaHora(prediccion.generado_en) }}</span>
      </div>

      <div class="genio-numeros">
        <div
          v-for="(n, i) in prediccion.numeros"
          :key="`${prediccion.generado_en}-${i}`"
          class="genio-numero"
          :style="{ animationDelay: `${i * 0.18}s` }"
        >
          {{ String(n).padStart(sorteoSeleccionado?.loteria?.longitud_num ?? 3, '0') }}
        </div>
      </div>

      <div class="genio-patrones">
        <div v-for="p in prediccion.patrones" :key="p.etiqueta" class="genio-patron">
          <span class="genio-patron-etiqueta">{{ p.etiqueta }}</span>
          <span class="genio-patron-valor">{{ p.valor }}</span>
        </div>
      </div>

      <div class="genio-atribucion">
        <span class="genio-sello-mini" aria-hidden="true">✦</span>
        <p>
          <strong>Del más allá:</strong> la intención que le diste al consultar.<br>
          <strong>De la estadística:</strong> los sorteos calificados y sus patrones.<br>
          El genio no ve el futuro; lee el pasado y lo interpreta con intención.
        </p>
      </div>

      <p class="genio-aviso">{{ prediccion.mensaje }}</p>
    </section>

    <section v-else class="genio-espera">
      <div class="genio-reloj" aria-hidden="true">🕯</div>
      <p>El genio espera un sorteo abierto para leer sus señales.</p>
      <p class="hint">Cuando haya un próximo sorteo abierto, podrás pedir tu primera predicción.</p>
    </section>

    <p class="genio-legal">
      Juego de entretenimiento. Las predicciones se calculan con estadística histórica y no garantizan resultados.
    </p>
  </div>
</template>

<style scoped>
.genio-page {
  position: relative;
  min-height: 100%;
  padding: 32px 20px 56px;
  overflow: hidden;
}
.genio-astro {
  position: fixed;
  inset: 0;
  pointer-events: none;
  opacity: .55;
  background:
    radial-gradient(circle at 15% 15%, rgba(168, 85, 247, .18), transparent 35%),
    radial-gradient(circle at 85% 10%, rgba(56, 189, 248, .14), transparent 30%),
    radial-gradient(circle at 50% 90%, rgba(251, 191, 36, .10), transparent 40%);
}
.genio-astro span {
  position: absolute;
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 0 8px rgba(255, 255, 255, .7);
  animation: genio-brillo 4s ease-in-out infinite;
}
@keyframes genio-brillo { 0%, 100% { opacity: .15; } 50% { opacity: .9; } }

.genio-hero {
  position: relative;
  max-width: 860px;
  margin: 40px auto 32px;
  text-align: center;
  padding: 44px 30px 36px;
  border-radius: 28px;
  border: 1px solid rgba(255, 213, 79, .25);
  background:
    radial-gradient(circle at 50% -20%, rgba(255, 213, 79, .16), transparent 55%),
    linear-gradient(180deg, rgba(20, 18, 36, .92), rgba(10, 10, 20, .94));
  box-shadow: 0 30px 90px rgba(0, 0, 0, .55), inset 0 1px 0 rgba(255, 255, 255, .08);
}
.genio-luna {
  position: absolute;
  top: -52px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 58px;
  color: #ffd75e;
  text-shadow: 0 0 30px rgba(255, 215, 94, .8), 0 0 80px rgba(255, 140, 0, .35);
  animation: genio-flotar 5s ease-in-out infinite;
}
@keyframes genio-flotar { 0%, 100% { transform: translate(-50%, 0); } 50% { transform: translate(-50%, -10px); } }

.genio-hero h1 {
  margin: 10px 0 10px;
  font-size: clamp(38px, 7vw, 68px);
  line-height: 1;
  letter-spacing: -2px;
  background: linear-gradient(180deg, #fff8dc, #ffd75e 55%, #d99b1f);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  filter: drop-shadow(0 8px 30px rgba(255, 200, 60, .25));
}
.genio-sub {
  max-width: 620px;
  margin: 0 auto 26px;
  color: var(--muted);
  font-size: 16px;
  line-height: 1.65;
}
.genio-consulta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  align-items: flex-end;
  justify-content: center;
}
.genio-consulta .campo { flex: 1 1 280px; max-width: 420px; }
.genio-consulta select {
  width: 100%;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, .14);
  background: #171326;
  color: #f8f5ff;
  font: inherit;
  outline: none;
  color-scheme: dark;
  appearance: auto;
}
.genio-consulta select:focus {
  border-color: rgba(255, 213, 79, .7);
  box-shadow: 0 0 0 3px rgba(255, 213, 79, .12);
}
.genio-btn { min-width: 220px; }
.genio-error { margin: 16px 0 0; }

.genio-resultado {
  position: relative;
  max-width: 940px;
  margin: 0 auto;
  padding: 30px;
  border-radius: 26px;
  border: 1px solid rgba(168, 85, 247, .3);
  background:
    radial-gradient(circle at 50% 0%, rgba(168, 85, 247, .16), transparent 45%),
    linear-gradient(180deg, rgba(22, 20, 40, .96), rgba(10, 10, 20, .98));
  box-shadow: 0 30px 80px rgba(0, 0, 0, .5);
}
.genio-resultado-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 22px;
}
.genio-resultado-head h2 { margin: 4px 0 0; font-size: 26px; }

.genio-numeros {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(84px, 1fr));
  gap: 14px;
  margin: 8px 0 26px;
}
.genio-numero {
  position: relative;
  aspect-ratio: 1;
  display: grid;
  place-items: center;
  border-radius: 22px;
  font-size: clamp(34px, 6vw, 56px);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: #fff6d8;
  border: 1px solid rgba(255, 213, 79, .55);
  background:
    radial-gradient(circle at 30% 20%, rgba(255, 255, 255, .22), transparent 45%),
    linear-gradient(145deg, #2b2416, #120f09);
  box-shadow: 0 0 0 1px rgba(0, 0, 0, .4), 0 14px 40px rgba(255, 200, 60, .12);
  animation: genio-entrar .65s cubic-bezier(.2, 1.4, .4, 1) both;
  overflow: hidden;
}
.genio-numero::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(110deg, transparent 30%, rgba(255, 240, 180, .45) 48%, transparent 65%);
  transform: translateX(-120%);
  animation: genio-bruslo 2.8s ease-in-out infinite;
}
@keyframes genio-entrar {
  0% { opacity: 0; transform: translateY(18px) scale(.86); filter: blur(6px); }
  100% { opacity: 1; transform: translateY(0) scale(1); filter: blur(0); }
}
@keyframes genio-bruslo { 0%, 55% { transform: translateX(-120%); } 100% { transform: translateX(120%); } }

.genio-patrones {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
}
.genio-patron {
  padding: 14px 16px;
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, .1);
  background: rgba(255, 255, 255, .035);
}
.genio-patron-etiqueta {
  display: block;
  font-size: 11px;
  letter-spacing: .12em;
  text-transform: uppercase;
  color: #c9b06a;
  margin-bottom: 6px;
}
.genio-patron-valor { font-size: 14px; color: var(--muted); line-height: 1.45; }

.genio-aviso {
  margin: 22px 0 0;
  padding: 14px 16px;
  border-radius: 14px;
  border-left: 3px solid #ffd75e;
  background: rgba(255, 213, 79, .06);
  color: var(--muted);
  font-size: 14px;
  line-height: 1.55;
}

.genio-frase {
  display: block;
  margin-top: 12px;
  color: #ffd75e;
  font-size: 14px;
  font-style: italic;
}

.genio-escuchando {
  max-width: 520px;
  margin: 80px auto;
  text-align: center;
  padding: 34px 24px;
  border-radius: 24px;
  border: 1px dashed rgba(168, 85, 247, .4);
  background: rgba(168, 85, 247, .05);
}

.genio-circulo {
  position: relative;
  width: 120px;
  height: 120px;
  margin: 0 auto 24px;
}

.genio-circulo span {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 1px solid rgba(255, 213, 79, .55);
  animation: genio-rotar 2.4s linear infinite;
}

.genio-circulo span:nth-child(2) {
  inset: 16px;
  border-color: rgba(168, 85, 247, .7);
  border-style: dashed;
  animation-direction: reverse;
  animation-duration: 3.4s;
}

@keyframes genio-rotar { to { transform: rotate(360deg); } }

.genio-atribucion {
  display: flex;
  gap: 14px;
  align-items: flex-start;
  margin: 22px 0 0;
  padding: 16px 18px;
  border-radius: 16px;
  border: 1px solid rgba(255, 213, 79, .22);
  background: linear-gradient(180deg, rgba(255, 213, 79, .08), rgba(255, 213, 79, .02));
  color: var(--muted);
  font-size: 14px;
  line-height: 1.6;
}

.genio-atribucion strong { color: #ffd75e; }

.genio-sello-mini {
  flex: 0 0 auto;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  border: 1px solid rgba(255, 213, 79, .55);
  color: #ffd75e;
  font-size: 16px;
  box-shadow: 0 0 18px rgba(255, 213, 79, .25);
}

.genio-espera {
  max-width: 620px;
  margin: 80px auto;
  text-align: center;
  color: var(--muted);
}
.genio-reloj {
  font-size: 64px;
  filter: drop-shadow(0 0 24px rgba(255, 215, 94, .35));
  animation: genio-flotar 4s ease-in-out infinite;
}
.genio-legal {
  max-width: 720px;
  margin: 40px auto 0;
  text-align: center;
  font-size: 12px;
  color: var(--faint);
  line-height: 1.6;
}
@media (max-width: 480px) {
  .genio-atribucion { flex-direction: column; }
  .genio-sello-mini { margin-top: 2px; }
}
@media (prefers-reduced-motion: reduce) {
  .genio-astro span,
  .genio-luna,
  .genio-numero,
  .genio-numero::after,
  .genio-circulo span,
  .genio-reloj { animation: none !important; }
}
@media (max-width: 640px) {
  .genio-page { padding: 18px 12px 40px; }
  .genio-hero { padding: 36px 18px 28px; margin-top: 24px; }
  .genio-resultado { padding: 22px 16px; }
  .genio-resultado-head { flex-direction: column; }
}
</style>