<script setup lang="ts">
import { computed } from 'vue'
import type { Apuesta } from '@/types'
import { colones, fechaHora } from '@/utils/formato'

const props = defineProps<{ apuesta: Apuesta }>()
const emit = defineEmits<{ revelar: [Apuesta] }>()

const revelado = computed(
  () =>
    props.apuesta.boleto_tapado &&
    props.apuesta.sorteo?.estado === 'pagado' &&
    props.apuesta.numeros.length > 0,
)

const acierto = (n: number): boolean => {
  if (props.apuesta.estado === 'pendiente') return false
  return props.apuesta.sorteo?.numeros_ganadores.includes(n) ?? false
}

const premio = computed(() => {
  if (!revelado.value) return '—'
  return props.apuesta.premio > 0 ? colones(props.apuesta.premio) : '—'
})

const numero = (n: number): string => String(n).padStart(2, '0')
</script>

<template>
  <article class="boleto-tapado-card" :class="{ 'is-revealed': revelado }">
    <div class="boleto-tapado-edge" aria-hidden="true"></div>

    <header class="boleto-tapado-top">
      <div class="boleto-tapado-emblema" aria-hidden="true">{{ revelado ? '🐔' : '🔒' }}</div>
      <div class="boleto-tapado-titulo">
        <p class="eyebrow">{{ revelado ? 'Boleto calificado' : 'Boleto tapado' }}</p>
        <h2>{{ apuesta.sorteo?.titulo ?? 'Sorteo' }}</h2>
        <p class="boleto-tapado-meta">
          {{ apuesta.sorteo?.loteria?.nombre ?? 'Lotería' }} · {{ fechaHora(apuesta.created_at) }}
        </p>
      </div>
      <span class="badge" :class="revelado ? 'badge-gold' : ''">
        {{ revelado ? 'Revelado' : 'Tapado' }}
      </span>
    </header>

    <div class="boleto-tapado-cuerpo">
      <template v-if="revelado">
        <div class="boleto-tapado-numeros">
          <span
            v-for="(n, i) in apuesta.numeros"
            :key="`${n}-${i}`"
            class="boleto-tapado-numero"
            :class="{ 'numero-acierto': acierto(n) }"
            :style="{ animationDelay: `${i * 0.14}s` }"
          >{{ numero(n) }}</span>
        </div>

        <div class="boleto-tapado-resumen">
          <span>Aciertos <strong>{{ apuesta.aciertos }}</strong></span>
          <span class="texto-gold">{{ premio }}</span>
          <button class="btn btn-ghost btn-sm" type="button" @click="emit('revelar', apuesta)">
            Ver boleto
          </button>
        </div>
      </template>

      <template v-else>
        <div class="boleto-tapado-selena">
          <div class="boleto-tapado-cifra" aria-hidden="true">¿?</div>
          <div class="boleto-tapado-selena-texto">
            <strong>Número guardado por el gallo</strong>
            <p>
              El gallo eligió tu boleto al azar y lo guarda hasta que el sorteo se califique.
              Tu número no está disponible antes de esa calificación.
            </p>
          </div>
        </div>

        <div class="boleto-tapado-resumen">
          <span>Costo <strong>{{ colones(apuesta.monto) }}</strong></span>
          <span>Estado <strong>Tapado</strong></span>
          <span class="boleto-tapado-cadencia">Se revela al calificar</span>
        </div>
      </template>
    </div>
  </article>
</template>

<style scoped>
.boleto-tapado-card {
  position: relative;
  overflow: hidden;
  padding: 22px;
  border-radius: 24px;
  border: 1px solid rgba(245, 185, 66, 0.42);
  background:
    radial-gradient(circle at 12% 8%, rgba(245, 185, 66, 0.14), transparent 32%),
    linear-gradient(150deg, #1b1230, #0c0916 62%);
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.35);
  transition: border-color 0.3s, box-shadow 0.3s;
}

.boleto-tapado-card::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: linear-gradient(115deg, transparent 20%, rgba(255, 255, 255, 0.1) 45%, transparent 70%);
  transform: translateX(-120%);
}

.boleto-tapado-card.is-revealed {
  border-color: rgba(255, 213, 79, 0.72);
  box-shadow: 0 24px 70px rgba(245, 185, 66, 0.12), 0 24px 60px rgba(0, 0, 0, 0.35);
}

.boleto-tapado-edge {
  position: absolute;
  top: 18px;
  bottom: 18px;
  left: -5px;
  width: 10px;
  border-radius: 999px;
  background: repeating-linear-gradient(180deg, transparent 0 8px, rgba(245, 185, 66, 0.28) 8px 14px);
  opacity: 0.65;
}

.boleto-tapado-top {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding-left: 10px;
}

.boleto-tapado-emblema {
  flex: 0 0 auto;
  width: 62px;
  height: 62px;
  display: grid;
  place-items: center;
  font-size: 30px;
  border-radius: 20px;
  background: radial-gradient(circle at 35% 25%, #2b2418, #14110c 70%);
  border: 1px solid rgba(255, 213, 79, 0.4);
  box-shadow: 0 0 24px rgba(255, 213, 79, 0.12);
  animation: brillo 2.6s ease-in-out infinite;
}

.boleto-tapado-titulo {
  flex: 1 1 auto;
  min-width: 0;
}

.boleto-tapado-titulo h2 {
  margin: 2px 0 2px;
  font-size: 22px;
  line-height: 1.1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.boleto-tapado-meta {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
}

.boleto-tapado-cuerpo {
  position: relative;
  margin-top: 18px;
  padding: 16px;
  border-radius: 18px;
  border: 1px dashed rgba(255, 213, 79, 0.32);
  background: rgba(255, 255, 255, 0.025);
}

.boleto-tapado-numeros {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: center;
  margin: 2px 0 16px;
}

.boleto-tapado-numero {
  width: 62px;
  height: 62px;
  display: grid;
  place-items: center;
  border-radius: 18px;
  border: 1px solid rgba(255, 213, 79, 0.45);
  background: linear-gradient(180deg, rgba(245, 185, 66, 0.2), rgba(245, 185, 66, 0.08));
  color: var(--gold);
  font-family: var(--display);
  font-size: 26px;
  font-weight: 700;
  box-shadow: inset 0 0 18px rgba(245, 185, 66, 0.12);
  animation: aparecerNumero 0.65s cubic-bezier(0.2, 0.9, 0.25, 1.2) both;
}

.boleto-tapado-numero.numero-acierto {
  border-color: #7ee7a8;
  background: linear-gradient(180deg, rgba(126, 231, 168, 0.24), rgba(126, 231, 168, 0.08));
  color: #b8ffd3;
  box-shadow: 0 0 22px rgba(126, 231, 168, 0.28);
}

.boleto-tapado-resumen {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 22px;
  align-items: center;
  justify-content: space-between;
  color: var(--muted);
  font-size: 14px;
}

.boleto-tapado-resumen strong {
  color: var(--text);
  font-family: var(--display);
  font-size: 17px;
}

.boleto-tapado-selena {
  display: flex;
  gap: 16px;
  align-items: center;
}

.boleto-tapado-cifra {
  flex: 0 0 auto;
  width: 88px;
  height: 88px;
  display: grid;
  place-items: center;
  border-radius: 24px;
  border: 1px dashed rgba(255, 213, 79, 0.5);
  background:
    radial-gradient(circle at 50% 45%, rgba(245, 185, 66, 0.16), transparent 65%),
    #14110c;
  color: var(--gold);
  font-family: var(--display);
  font-size: 34px;
  letter-spacing: 1px;
  animation: brillo 2.2s ease-in-out infinite;
}

.boleto-tapado-selena-texto {
  min-width: 0;
}

.boleto-tapado-selena-texto strong {
  display: block;
  color: var(--text);
  font-size: 15px;
}

.boleto-tapado-selena-texto p {
  margin: 4px 0 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.4;
}

.boleto-tapado-cadencia {
  width: 100%;
  color: var(--faint);
  font-size: 12px;
}

@keyframes brillo {
  0%, 100% { box-shadow: 0 0 18px rgba(255, 213, 79, 0.08); }
  50% { box-shadow: 0 0 34px rgba(255, 213, 79, 0.3); }
}

@keyframes aparecerNumero {
  from { opacity: 0; transform: translateY(18px) scale(0.7); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

@media (max-width: 640px) {
  .boleto-tapado-card { padding: 18px; }
  .boleto-tapado-titulo h2 { font-size: 19px; }
  .boleto-tapado-cifra { width: 72px; height: 72px; font-size: 28px; }
  .boleto-tapado-numero { width: 54px; height: 54px; font-size: 22px; }
}

@media (prefers-reduced-motion: reduce) {
  .boleto-tapado-emblema,
  .boleto-tapado-cifra,
  .boleto-tapado-numero {
    animation: none;
  }
}
</style>