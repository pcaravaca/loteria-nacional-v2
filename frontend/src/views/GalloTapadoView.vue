<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { colones, fechaHora } from '@/utils/formato'
import type { Apuesta, Sorteo } from '@/types'
import ApuestaModal from '@/components/ApuestaModal.vue'
import BoletoTapadoCard from '@/components/BoletoTapadoCard.vue'
import BoletoTapadoModal from '@/components/BoletoTapadoModal.vue'
import EmptyState from '@/components/EmptyState.vue'

const sorteos = ref<Sorteo[]>([])
const cargando = ref(true)
const error = ref('')
const sorteoParaJugar = ref<Sorteo | null>(null)
const recienComprado = ref<string | null>(null)
const misBoletos = ref<Apuesta[]>([])
const cargandoBoletos = ref(false)
const errorBoletos = ref('')
const boletoRevelado = ref<Apuesta | null>(null)

async function cargarBoletos() {
  cargandoBoletos.value = true
  errorBoletos.value = ''
  try {
    const { data: res } = await api.get('/apuestas/mias')
    const lista: Apuesta[] = Array.isArray(res) ? res : ((res as any).items ?? [])
    misBoletos.value = lista
      .filter((a) => a.boleto_tapado)
      .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
      .slice(0, 5)
  } catch {
    errorBoletos.value = 'No se pudieron cargar tus boletos tapados.'
  } finally {
    cargandoBoletos.value = false
  }
}

function comprado() {
	const titulo = sorteoParaJugar.value?.titulo ?? 'el sorteo'
	recienComprado.value = `Boleto tapado registrado para ${titulo}. Se revelará cuando el sorteo se califique.`
	sorteoParaJugar.value = null
	cargarBoletos()
}

onMounted(async () => {
  await cargarBoletos()
  try {
    const { data } = await api.get<Sorteo[]>('/sorteos', { params: { estado: 'abierto' } })
    sorteos.value = data.slice(0, 6)
  } catch {
    error.value = 'No se pudieron cargar los sorteos para el gallo.'
  } finally {
    cargando.value = false
  }
})
</script>

<template>
  <div class="gallo-page">
    <div class="gallo-huella" aria-hidden="true">
      <span v-for="i in 18" :key="i" :style="{ left: `${(i * 53) % 100}%`, top: `${(i * 29) % 100}%`, animationDelay: `${(i % 5) * 0.6}s` }" />
    </div>

    <section class="gallo-hero">
      <div class="gallo-casco" aria-hidden="true">
        <span class="gallo-huevo">🥚</span>
        <span class="gallo-gallo">🐔</span>
        <span class="gallo-anillo"></span>
      </div>
      <p class="eyebrow">Boleto secreto del gallo</p>
      <h1>Gallo Tapado</h1>
      <p class="gallo-sub">
        El gallo elige un número antes de que tú veas el boleto. Lo guarda en su mano
        hasta que el sorteo tenga resultado y entonces lo deja caer para que puedas
        comprobar si el gallo acertó contigo.
      </p>

      <div class="gallo-resumen">
        <div class="gallo-punto">
          <span class="gallo-numero-grande">¿?</span>
          <span class="gallo-etiqueta">Tu número</span>
        </div>
        <div class="gallo-punto">
          <span class="gallo-numero-grande">1</span>
          <span class="gallo-etiqueta">Número elegido</span>
        </div>
        <div class="gallo-punto">
          <span class="gallo-numero-grande">¿?</span>
          <span class="gallo-etiqueta">Revelado al calificar</span>
        </div>
      </div>
    </section>

    <p v-if="error" class="error gallo-error">{{ error }}</p>
    <p v-if="recienComprado" class="gallo-ok">{{ recienComprado }}</p>

    <section class="gallo-mio">
      <div class="section-title">
        <span>Tu boleto</span>
        <button class="btn btn-ghost btn-sm" type="button" :disabled="cargandoBoletos" @click="cargarBoletos">
          Actualizar
        </button>
      </div>

      <div v-if="cargandoBoletos" class="cargando"><span class="spinner"></span> Consultando al gallo…</div>
      <p v-else-if="errorBoletos" class="error">{{ errorBoletos }}</p>

      <div v-else-if="misBoletos.length" class="gallo-mio-lista">
        <BoletoTapadoCard
          v-for="a in misBoletos"
          :key="a.id"
          :apuesta="a"
          @revelar="boletoRevelado = $event"
        />
      </div>

      <div v-else class="gallo-vacio">
        <EmptyState
          icono="🐔"
          titulo="Todavía no tienes boleto tapado"
          texto="Compra uno arriba y el gallo lo guardará hasta que el sorteo se califique."
        />
      </div>
    </section>

    <section class="gallo-juegos">
      <div class="section-title">Boletos disponibles</div>
      <div v-if="cargando" class="cargando"><span class="spinner"></span> El gallo busca un sorteo…</div>

      <div v-else-if="!sorteos.length" class="gallo-vacio">
        <EmptyState icono="🐔" titulo="No hay sorteos abiertos" texto="Vuelve pronto para comprar tu boleto tapado." />
      </div>

      <div v-else class="grid grid-3">
        <article v-for="s in sorteos" :key="s.id" class="gallo-carta">
          <div class="gallo-carta-top">
            <span class="badge">{{ s.loteria?.tipo === 'quiniela' ? 'Quiniela' : 'Lotería' }}</span>
            <span class="gallo-dia">{{ fechaHora(s.fecha) }}</span>
          </div>
          <h2>{{ s.titulo }}</h2>
          <p class="gallo-juego">{{ s.loteria?.nombre }}</p>
          <div class="gallo-carta-datos">
            <span>Número <strong>secreto</strong></span>
            <span>Costo <strong>{{ colones(s.loteria?.costo_numero ?? 0) }}</strong></span>
          </div>
          <button class="btn btn-primary gallo-comprar" @click="sorteoParaJugar = s">
            Comprar boleto tapado
          </button>
          <p class="gallo-mini">El número se revela solo cuando el sorteo se califica.</p>
        </article>
      </div>
    </section>

    <p class="gallo-legal">
      Juego de entretenimiento. El boleto tapado es un número aleatorio generado por el sistema.
    </p>

    <ApuestaModal
      v-if="sorteoParaJugar"
      :sorteo="sorteoParaJugar"
      tapado
      @cerrar="sorteoParaJugar = null"
      @ok="comprado"
    />
    <BoletoTapadoModal
      v-if="boletoRevelado"
      :apuesta="boletoRevelado"
      @cerrar="boletoRevelado = null"
    />
  </div>
</template>

<style scoped>
.gallo-page {
  position: relative;
  min-height: 100%;
  padding: 32px 20px 56px;
  overflow: hidden;
}
.gallo-huella {
  position: fixed;
  inset: 0;
  pointer-events: none;
  opacity: .4;
  background: radial-gradient(circle at 80% 10%, rgba(251, 191, 36, .14), transparent 35%);
}
.gallo-huella span {
  position: absolute;
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: #ffd75e;
  box-shadow: 0 0 6px rgba(255, 215, 94, .7);
  animation: gallo-pinka 3.4s ease-in-out infinite;
}
@keyframes gallo-pinka { 0%, 100% { opacity: .1; } 50% { opacity: .8; } }

.gallo-hero {
  position: relative;
  max-width: 880px;
  margin: 30px auto 26px;
  text-align: center;
  padding: 44px 28px 34px;
  border-radius: 28px;
  border: 1px solid rgba(255, 213, 79, .28);
  background:
    radial-gradient(circle at 50% -10%, rgba(251, 191, 36, .18), transparent 55%),
    linear-gradient(180deg, rgba(32, 24, 12, .94), rgba(12, 10, 8, .96));
  box-shadow: 0 30px 90px rgba(0, 0, 0, .55), inset 0 1px 0 rgba(255, 255, 255, .08);
}
.gallo-casco {
  position: relative;
  width: 180px;
  height: 180px;
  margin: 0 auto 18px;
  display: grid;
  place-items: center;
}
.gallo-huevo {
  position: absolute;
  font-size: 110px;
  filter: drop-shadow(0 18px 30px rgba(0, 0, 0, .5));
  animation: gallo-giro 8s ease-in-out infinite;
}
.gallo-gallo {
  position: relative;
  font-size: 82px;
  margin-left: 34px;
  filter: drop-shadow(0 0 26px rgba(255, 215, 94, .45));
  animation: gallo-pulso 2.6s ease-in-out infinite;
}
.gallo-anillo {
  position: absolute;
  inset: 0;
  border: 1px dashed rgba(255, 213, 79, .45);
  border-radius: 50%;
  animation: gallo-giro 20s linear infinite;
}
@keyframes gallo-giro { to { transform: rotate(360deg); } }
@keyframes gallo-pulso { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.08); } }
@keyframes gallo-giro2 { to { transform: rotate(360deg); } }

.gallo-hero h1 {
  margin: 8px 0 10px;
  font-size: clamp(38px, 7vw, 66px);
  line-height: 1;
  letter-spacing: -2px;
  background: linear-gradient(180deg, #fff8dc, #ffd75e 55%, #d99b1f);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.gallo-sub {
  max-width: 650px;
  margin: 0 auto 24px;
  color: var(--muted);
  font-size: 16px;
  line-height: 1.65;
}
.gallo-resumen {
  display: flex;
  justify-content: center;
  gap: 14px;
  flex-wrap: wrap;
}
.gallo-punto {
  min-width: 140px;
  padding: 16px 20px;
  border-radius: 18px;
  border: 1px solid rgba(255, 213, 79, .22);
  background: rgba(0, 0, 0, .22);
  display: grid;
  gap: 4px;
}
.gallo-numero-grande {
  font-size: 34px;
  font-weight: 800;
  color: #ffd75e;
  font-variant-numeric: tabular-nums;
}
.gallo-etiqueta { font-size: 12px; color: var(--faint); text-transform: uppercase; letter-spacing: .1em; }

.gallo-error { text-align: center; }
.gallo-ok {
  max-width: 720px;
  margin: 0 auto 18px;
  padding: 14px 18px;
  border-radius: 14px;
  border-left: 3px solid #4ade80;
  background: rgba(74, 222, 128, .08);
  color: #bbf7d0;
  text-align: center;
}

.gallo-juegos { max-width: 1180px; margin: 0 auto; }
.gallo-carta {
  padding: 22px;
  border-radius: 22px;
  border: 1px solid rgba(255, 255, 255, .1);
  background: linear-gradient(180deg, rgba(255, 255, 255, .045), rgba(255, 255, 255, .015));
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: transform .25s ease, border-color .25s ease, box-shadow .25s ease;
}
.gallo-carta:hover {
  transform: translateY(-4px);
  border-color: rgba(255, 213, 79, .35);
  box-shadow: 0 20px 50px rgba(0, 0, 0, .35);
}
.gallo-carta-top { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
.gallo-dia { font-size: 12px; color: var(--faint); }
.gallo-carta h2 { margin: 0; font-size: 22px; }
.gallo-juego { margin: 0; color: var(--muted); font-size: 14px; }
.gallo-carta-datos {
  display: flex;
  gap: 18px;
  margin-top: 4px;
  padding: 12px 14px;
  border-radius: 14px;
  background: rgba(0, 0, 0, .2);
  font-size: 14px;
}
.gallo-carta-datos strong { color: #ffd75e; }
.gallo-comprar { width: 100%; }
.gallo-mini { margin: 0; font-size: 12px; color: var(--faint); }

.gallo-vacio { margin: 40px 0; }
.gallo-mio {
  position: relative;
  max-width: 1180px;
  margin: 0 auto 28px;
}

.gallo-mio .section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.gallo-mio-lista {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.gallo-legal {
  max-width: 760px;
  margin: 40px auto 0;
  text-align: center;
  font-size: 12px;
  color: var(--faint);
  line-height: 1.6;
}
@media (max-width: 640px) {
  .gallo-page { padding: 18px 12px 40px; }
  .gallo-hero { padding: 32px 18px 26px; margin-top: 18px; }
  .gallo-casco { width: 150px; height: 150px; }
  .gallo-huevo { font-size: 88px; }
  .gallo-gallo { font-size: 66px; margin-left: 24px; }
  .gallo-punto { min-width: 110px; padding: 12px 14px; }
  .gallo-numero-grande { font-size: 26px; }
}
</style>