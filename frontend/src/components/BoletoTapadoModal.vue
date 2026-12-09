<script setup lang="ts">
import { computed } from 'vue'
import Modal from '@/components/Modal.vue'
import type { Apuesta } from '@/types'
import { colones, fechaHora } from '@/utils/formato'

const props = defineProps<{ apuesta: Apuesta }>()
const emit = defineEmits<{ cerrar: [] }>()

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

const numero = (n: number): string => String(n).padStart(2, '0')

const confetti = Array.from({ length: 42 }, (_, i) => ({
  left: `${(i * 37) % 100}%`,
  delay: `${(i % 12) * 0.08}s`,
  duration: `${1.8 + (i % 9) * 0.12}s`,
  color: ['#f5b942', '#7ee7a8', '#c4b5fd', '#38bdf8', '#ff8fa3'][i % 5],
}))

const premio = computed(() => (props.apuesta.premio > 0 ? colones(props.apuesta.premio) : '—'))
</script>

<template>
  <Modal
    titulo="Tu boleto del gallo"
    :sub="`${apuesta.sorteo?.titulo ?? 'Sorteo'} · ${fechaHora(apuesta.created_at)}`"
    :mostrar-cerrar="true"
    @cerrar="emit('cerrar')"
  >
    <div class="boleto-modal">
      <div class="boleto-modal-emblema" aria-hidden="true">🐔</div>
      <p class="boleto-modal-msg">
        El gallo eligió este boleto y ahora lo revela. Antes de que el sorteo se calificara,
        tu número no existía para ti.
      </p>

      <div v-if="revelado" class="boleto-modal-numeros">
        <span
          v-for="(n, i) in apuesta.numeros"
          :key="`${n}-${i}`"
          class="boleto-modal-numero"
          :class="{ 'numero-acierto': acierto(n) }"
          :style="{ animationDelay: `${i * 0.14}s` }"
        >{{ numero(n) }}</span>
      </div>

      <div class="boleto-modal-datos">
        <div><span>Aciertos</span><strong>{{ apuesta.aciertos }}</strong></div>
        <div><span>Premio</span><strong>{{ premio }}</strong></div>
        <div><span>Costo</span><strong>{{ colones(apuesta.monto) }}</strong></div>
      </div>

      <div v-if="apuesta.aciertos > 0" class="confetti" aria-hidden="true">
        <span
          v-for="(c, i) in confetti"
          :key="i"
          :style="{
            left: c.left,
            animationDelay: c.delay,
            animationDuration: c.duration,
            color: c.color,
          }"
        ></span>
      </div>

      <p v-if="apuesta.aciertos > 0" class="boleto-modal-premio">
        ¡Encontraste {{ apuesta.aciertos }} número{{ apuesta.aciertos === 1 ? '' : 's' }}!
      </p>
      <p v-else class="boleto-modal-premio">Sin coincidencias en esta jugada.</p>

      <p class="boleto-modal-nota">
        El número se reveló al calificar el sorteo; antes de esa fecha el boleto quedó tapado.
      </p>
    </div>

    <template #acciones>
      <button class="btn btn-primary" type="button" @click="emit('cerrar')">Cerrar</button>
    </template>
  </Modal>
</template>

<style scoped>
.boleto-modal {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  text-align: center;
  padding: 8px 0 4px;
}

.boleto-modal-emblema {
  width: 92px;
  height: 92px;
  display: grid;
  place-items: center;
  font-size: 46px;
  border-radius: 28px;
  background: radial-gradient(circle at 35% 25%, #2b2418, #14110c 70%);
  border: 1px solid rgba(255, 213, 79, 0.45);
  box-shadow: 0 0 34px rgba(255, 213, 79, 0.16);
  animation: brillo 2.4s ease-in-out infinite;
}

.boleto-modal-msg {
  max-width: 440px;
  margin: 0;
  color: var(--muted);
  font-size: 14px;
  line-height: 1.5;
}

.boleto-modal-numeros {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  justify-content: center;
  margin: 4px 0 8px;
}

.boleto-modal-numero {
  width: 82px;
  height: 82px;
  display: grid;
  place-items: center;
  border-radius: 24px;
  border: 1px solid rgba(255, 213, 79, 0.55);
  background: linear-gradient(180deg, rgba(245, 185, 66, 0.22), rgba(245, 185, 66, 0.08));
  color: var(--gold);
  font-family: var(--display);
  font-size: 34px;
  font-weight: 700;
  box-shadow: inset 0 0 22px rgba(245, 185, 66, 0.14);
  animation: aparecerNumero 0.7s cubic-bezier(0.2, 0.9, 0.25, 1.2) both;
}

.boleto-modal-numero.numero-acierto {
  border-color: #7ee7a8;
  background: linear-gradient(180deg, rgba(126, 231, 168, 0.26), rgba(126, 231, 168, 0.1));
  color: #b8ffd3;
  box-shadow: 0 0 30px rgba(126, 231, 168, 0.32);
}

.boleto-modal-datos {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
  max-width: 520px;
}

.boleto-modal-datos div {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.03);
}

.boleto-modal-datos span {
  color: var(--faint);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.boleto-modal-datos strong {
  color: var(--text);
  font-family: var(--display);
  font-size: 18px;
}

.boleto-modal-premio {
  margin: 0;
  color: var(--gold);
  font-family: var(--display);
  font-size: 20px;
  font-weight: 700;
}

.boleto-modal-nota {
  max-width: 460px;
  margin: 0;
  color: var(--faint);
  font-size: 12px;
  line-height: 1.45;
}

.confetti {
  position: relative;
  width: 100%;
  height: 120px;
  overflow: hidden;
  pointer-events: none;
}

.confetti span {
  position: absolute;
  top: -20px;
  width: 8px;
  height: 14px;
  display: block;
  border-radius: 2px;
  opacity: 0.9;
  animation: caer 2.6s ease-in forwards;
}

@keyframes brillo {
  0%, 100% { box-shadow: 0 0 18px rgba(255, 213, 79, 0.1); }
  50% { box-shadow: 0 0 38px rgba(255, 213, 79, 0.34); }
}

@keyframes aparecerNumero {
  from { opacity: 0; transform: translateY(22px) scale(0.6); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

@keyframes caer {
  0% { opacity: 0; transform: translateY(-40px) rotate(0deg); }
  12% { opacity: 1; }
  100% { opacity: 0; transform: translateY(150px) rotate(360deg); }
}

@media (max-width: 640px) {
  .boleto-modal-numero { width: 66px; height: 66px; font-size: 26px; }
  .boleto-modal-datos { grid-template-columns: 1fr; }
}

@media (prefers-reduced-motion: reduce) {
  .boleto-modal-emblema,
  .boleto-modal-numero,
  .confetti span {
    animation: none;
  }
}
</style>