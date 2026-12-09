<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { SolicitudCajero } from '@/types'
import { colones, fechaHora } from '@/utils/formato'

const auth = useAuthStore()
const esOperador = computed(() => auth.esAdmin || auth.esAgente)

const pestaña = ref<'jugador' | 'operador'>('jugador')
const cargando = ref(false)
const error = ref('')
const mensaje = ref('')

const tipo = ref<'deposito' | 'retiro'>('deposito')
const monto = ref('')
const medio = ref('SINPE MOVIL')
const comprobante = ref('')
const enviando = ref(false)

const mis = ref<SolicitudCajero[]>([])
const pendientes = ref<SolicitudCajero[]>([])
const guardandoMedio = ref<number | null>(null)

const mediosRetiro = ['SINPE MOVIL', 'Transferencia bancaria', 'Efectivo']
const mediosDepósito = ['SINPE MOVIL']

async function cargar() {
  cargando.value = true
  error.value = ''
  try {
    mis.value = (await api.get<SolicitudCajero[]>('/cajero/solicitudes')).data
    if (esOperador.value) {
      pendientes.value = (await api.get<SolicitudCajero[]>('/admin/cajero/solicitudes?estado=pendiente')).data
    }
  } catch (e: any) {
    error.value = e.message ?? 'No se pudo cargar el cajero'
  } finally {
    cargando.value = false
  }
}

onMounted(cargar)

async function solicitar() {
  const valor = Number(monto.value)
  if (!valor || valor <= 0) {
    error.value = 'Ingresa un monto mayor a cero'
    return
  }
  if (tipo.value === 'deposito' && !comprobante.value.trim()) {
    error.value = 'Agrega la referencia del comprobante SINPE MOVIL'
    return
  }
  error.value = ''
  mensaje.value = ''
  enviando.value = true
  try {
    await api.post('/cajero/solicitudes', {
      tipo: tipo.value,
      monto: valor,
      medio: medio.value,
      comprobante: comprobante.value.trim(),
    })
    comprobante.value = ''
    monto.value = ''
    mensaje.value = tipo.value === 'deposito'
      ? 'Solicitud enviada. El agente o admin revisará el comprobante en la cuenta del banco antes de aprobar.'
      : 'Solicitud de retiro enviada. El agente o admin definirá la vía final del retiro.'
    await cargar()
  } catch (e: any) {
    error.value = e.message ?? 'No se pudo enviar la solicitud'
  } finally {
    enviando.value = false
  }
}

async function actualizarMedio(solicitud: SolicitudCajero) {
  guardandoMedio.value = solicitud.id
  try {
    await api.put(`/admin/cajero/${solicitud.id}`, { medio: solicitud.medio })
    mensaje.value = 'Vía de retiro actualizada.'
    await cargar()
  } catch (e: any) {
    error.value = e.message ?? 'No se pudo actualizar la vía'
  } finally {
    guardandoMedio.value = null
  }
}

async function aprobar(solicitud: SolicitudCajero) {
  if (!confirm(`¿Aprobar el depósito de ${colones(solicitud.monto)} de ${solicitud.usuario?.nombre ?? 'el jugador'}?`)) return
  try {
    await api.post(`/admin/cajero/${solicitud.id}/aprobar`)
    mensaje.value = 'Solicitud aprobada.'
    await cargar()
  } catch (e: any) {
    error.value = e.message ?? 'No se pudo aprobar'
  }
}

async function rechazar(solicitud: SolicitudCajero) {
  const motivo = prompt('Motivo del rechazo:')
  if (motivo === null) return
  try {
    await api.post(`/admin/cajero/${solicitud.id}/rechazar`, { motivo: motivo.trim() })
    mensaje.value = 'Solicitud rechazada.'
    await cargar()
  } catch (e: any) {
    error.value = e.message ?? 'No se pudo rechazar'
  }
}

const etiquetasEstado: Record<string, string> = {
  pendiente: 'Pendiente',
  aprobada: 'Aprobada',
  rechazada: 'Rechazada',
}
const etiquetasTipo: Record<string, string> = {
  deposito: 'Depósito',
  retiro: 'Retiro',
}
const claseEstado: Record<string, string> = {
  pendiente: 'badge-bad',
  aprobada: 'badge-ok',
  rechazada: 'badge-violet',
}
</script>

<template>
  <div>
    <div class="page-head">
      <div class="eyebrow">Tu cuenta</div>
      <h1>Cajero</h1>
    </div>

    <div v-if="error" class="alert alert-bad" style="margin-bottom: 14px">{{ error }}</div>
    <div v-if="mensaje" class="alert alert-ok" style="margin-bottom: 14px">{{ mensaje }}</div>

    <div class="tabs" style="margin-bottom: 18px">
      <button
        type="button"
        class="tab"
        :class="{ activa: pestaña === 'jugador' }"
        @click="pestaña = 'jugador'"
      >
        Yo
      </button>
      <button
        v-if="esOperador"
        type="button"
        class="tab"
        :class="{ activa: pestaña === 'operador' }"
        @click="pestaña = 'operador'"
      >
        Aprobaciones
      </button>
    </div>

    <div v-if="cargando" class="card">Cargando…</div>

    <template v-else-if="pestaña === 'jugador'">
      <div class="grid grid-2">
        <div class="card">
          <h3 style="margin-top: 0">Solicitud de movimiento</h3>

          <div class="tabs" style="margin: 14px 0">
            <button
              type="button"
              class="tab"
              :class="{ activa: tipo === 'deposito' }"
              @click="tipo = 'deposito'"
            >
              Depositar
            </button>
            <button
              type="button"
              class="tab"
              :class="{ activa: tipo === 'retiro' }"
              @click="tipo = 'retiro'"
            >
              Retirar
            </button>
          </div>

          <div class="campo">
            <label>Monto (₡)</label>
            <input v-model.number="monto" type="number" min="1" step="1" placeholder="0" />
          </div>

          <div class="campo">
            <label>Medio</label>
            <select v-model="medio" :disabled="tipo === 'deposito'">
              <option v-if="tipo === 'deposito'" v-for="m in mediosDepósito" :key="m" :value="m">{{ m }}</option>
              <option v-for="m in mediosRetiro" :key="m" :value="m">{{ m }}</option>
            </select>
          </div>

          <div class="campo">
            <label>Comprobante / referencia</label>
            <textarea
              v-model="comprobante"
              rows="3"
              :placeholder="tipo === 'deposito' ? 'Número o referencia del SINPE MOVIL' : 'Referencia de la operación (opcional)'"
            ></textarea>
            <small class="texto-muted">
              {{ tipo === 'deposito'
                ? 'El comprobante se revisa manualmente en la cuenta del banco antes de aprobar.'
                : 'El agente o admin puede cambiar la vía final antes de procesar el retiro.' }}
            </small>
          </div>

          <button type="button" class="btn btn-primary" :disabled="enviando" @click="solicitar">
            {{ enviando ? 'Enviando…' : tipo === 'deposito' ? 'Enviar depósito' : 'Enviar retiro' }}
          </button>
        </div>

        <div class="card">
          <h3 style="margin-top: 0">Mis solicitudes</h3>
          <div v-if="mis.length === 0" class="texto-muted">Todavía no tienes solicitudes de cajero.</div>
          <div v-else class="lista">
            <div
              v-for="s in [...mis].sort((a, b) => +new Date(b.creado_en) - +new Date(a.creado_en))"
              :key="s.id"
              class="fila"
            >
              <div style="flex: 1">
                <b>{{ etiquetasTipo[s.tipo] ?? s.tipo }} · {{ colones(s.monto) }}</b>
                <div class="texto-muted" style="font-size: 12px">
                  {{ s.medio }} · {{ fechaHora(s.creado_en) }}
                </div>
                <div v-if="s.comprobante" class="texto-muted" style="font-size: 12px">
                  Ref.: {{ s.comprobante }}
                </div>
              </div>
              <div style="display: flex; flex-direction: column; align-items: flex-end; gap: 4px">
                <span :class="['badge', claseEstado[s.estado] ?? '']">{{ etiquetasEstado[s.estado] ?? s.estado }}</span>
                <span v-if="s.revisado_en" class="texto-muted" style="font-size: 11px">
                  {{ fechaHora(s.revisado_en) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <div v-else class="card">
      <h3 style="margin-top: 0">Solicitudes pendientes</h3>
      <div v-if="pendientes.length === 0" class="texto-muted">No hay solicitudes pendientes.</div>
      <div v-else class="tabla-wrap">
        <table class="tabla">
          <thead>
            <tr>
              <th>Jugador</th>
              <th>Tipo</th>
              <th>Monto</th>
              <th>Medio</th>
              <th>Comprobante</th>
              <th>Solicitado</th>
              <th>Acciones</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in pendientes" :key="s.id">
              <td>
                <b>{{ s.usuario?.nombre ?? `#${s.usuario_id}` }}</b>
                <div class="texto-muted" style="font-size: 12px">{{ s.usuario?.email }}</div>
              </td>
              <td>{{ etiquetasTipo[s.tipo] ?? s.tipo }}</td>
              <td>{{ colones(s.monto) }}</td>
              <td>
                <select
                  v-if="s.tipo === 'retiro'"
                  :value="s.medio"
                  :disabled="guardandoMedio === s.id"
                  @change="actualizarMedio({ ...s, medio: ($event.target as HTMLSelectElement).value })"
                >
                  <option v-for="m in mediosRetiro" :key="m" :value="m">{{ m }}</option>
                </select>
                <span v-else>{{ s.medio }}</span>
              </td>
              <td>
                <code style="font-size: 12px">{{ s.comprobante || '—' }}</code>
              </td>
              <td class="texto-muted" style="font-size: 12px">{{ fechaHora(s.creado_en) }}</td>
              <td style="display: flex; gap: 6px; flex-wrap: wrap">
                <button v-if="s.tipo === 'deposito'" type="button" class="btn btn-primary btn-sm" @click="aprobar(s)">
                  Aprobar
                </button>
                <button type="button" class="btn btn-ghost btn-sm" @click="rechazar(s)">Rechazar</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="texto-muted" style="font-size: 12px; margin-top: 12px">
        Verifica el comprobante contra la cuenta del banco antes de aprobar. Un retiro pendiente puede cambiar de vía aquí.
      </div>
    </div>
  </div>
</template>

<style scoped>
.tabs .tab {
  border: 1px solid var(--border-soft);
  background: transparent;
  color: var(--texto-suave);
}
.tabs .tab.activa {
  background: var(--acento);
  color: #fff;
  border-color: var(--acento);
}
.lista .fila + .fila {
  border-top: 1px solid var(--border-soft);
}
.lista .fila {
  padding: 12px 0;
}
.tabla-wrap {
  overflow-x: auto;
}
</style>