<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Sorteo } from '@/types'
import { colones } from '@/utils/formato'
import Modal from '@/components/Modal.vue'
import NumPad from '@/components/NumPad.vue'

const props = defineProps<{ sorteo: Sorteo; tapado?: boolean; numerosIniciales?: number[] }>()
const emit = defineEmits<{ cerrar: []; ok: [] }>()

const auth = useAuthStore()
const numeros = ref<number[]>([])
const cargando = ref(false)
const error = ref('')

const maximo = computed(() => Math.pow(10, props.sorteo.loteria?.longitud_num ?? 2) - 1)
const maxNumeros = computed(() => props.sorteo.loteria?.max_numeros ?? 1)
const tapado = computed(() => !!props.tapado)
const monto = computed(() => (props.sorteo.loteria?.costo_numero ?? 0) * (tapado.value ? 1 : numeros.value.length))
const saldoDisponible = computed(() => auth.user?.saldo ?? 0)
const podeJugar = computed(() => {
	if (tapado.value) return monto.value <= saldoDisponible.value
	return numeros.value.length > 0 && numeros.value.length <= maxNumeros.value && monto.value <= saldoDisponible.value
})

onMounted(() => {
	if (!tapado.value && props.numerosIniciales?.length) {
		numeros.value = props.numerosIniciales.slice(0, maxNumeros.value)
	}
})

async function confirmar() {
  error.value = ''
  cargando.value = true
  try {
    await api.post('/apuestas', {
      sorteo_id: props.sorteo.id,
      numeros: tapado.value ? [] : numeros.value,
      boleto_tapado: tapado.value,
    })
    await auth.cargar()
    emit('ok')
  } catch (e: any) {
    error.value = e.message
  } finally {
    cargando.value = false
  }
}
</script>

<template>
  <Modal
    :titulo="sorteo.titulo"
    :sub="`${sorteo.loteria?.nombre} · ${colones(sorteo.loteria?.costo_numero ?? 0)} por número`"
    @cerrar="emit('cerrar')"
  >
    <div v-if="!tapado">
      <NumPad
        :etiqueta="'Elige tus números'"
        :max-seleccion="sorteo.loteria?.max_numeros ?? 1"
        :maximo="maximo"
        v-model="numeros"
      />
    </div>
    <div v-else class="boleto-tapado">
      <div class="boleto-tapado-emblema" aria-hidden="true">🐔</div>
      <h3>El gallo eligió tu boleto</h3>
      <p class="hint">
        Tu número fue sorteado en secreto y está en reserva. El gallo lo tapa hasta
        que el sorteo se califique; después aparecerá en <strong>Mis apuestas</strong>.
      </p>
      <div class="boleto-tapado-tarjeta">
        <div class="boleto-tapado-fila"><span>Número</span><strong class="mono">¿?</strong></div>
        <div class="boleto-tapado-fila"><span>Costo</span><strong class="mono">{{ colones(monto) }}</strong></div>
        <div class="boleto-tapado-fila"><span>Estado</span><strong class="texto-prim">Tapado</strong></div>
      </div>
    </div>

    <div v-if="!tapado" class="resumen-numeros">
      <span v-if="numeros.length === 0" class="vacio"> Tus números aparecerán aquí</span>
      <span v-for="n in numeros" :key="n" class="num">{{ String(n).padStart(2, '0') }}</span>
      <div style="flex: 1"></div>
      <div style="text-align: right">
        <div class="hint">Total a pagar</div>
        <div class="mono texto-prim" style="font-size: 19px">{{ colones(monto) }}</div>
      </div>
    </div>

    <p class="hint" style="margin-top: 10px">
      Saldo disponible: <span class="mono">{{ colones(saldoDisponible) }}</span>
    </p>

    <p v-if="error" class="error-text" style="margin-top: 12px">{{ error }}</p>

    <template #acciones>
      <button class="btn btn-ghost" @click="emit('cerrar')">Cancelar</button>
      <button class="btn btn-primary" :disabled="!puedeJugar || cargando" @click="confirmar">
        {{ cargando ? 'Registrando…' : `Jugar ${colones(monto)}` }}
      </button>
    </template>
  </Modal>
</template>
