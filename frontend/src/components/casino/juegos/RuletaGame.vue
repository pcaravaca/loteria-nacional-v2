<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { colones } from '@/utils/formato'
import { reproducir } from '@/utils/sfx'
import { colorDeCasilla, modalidadCompartida, modalidadPorCodigo, modalidadesDe } from './modalidades'

const props = defineProps<{
  resultado: any
  premio: number
  cargando: boolean
}>()
const emit = defineEmits<{ jugar: [Record<string, unknown>] }>()

const JUEGO = 'ruleta'
const modalidades = modalidadesDe(JUEGO)
const modalidad = modalidadCompartida(JUEGO)
const rueda = computed(() => modalidadPorCodigo(JUEGO, modalidad.value))
// Casillas por las que se apuesta: europea y americana, 0 al 36 (la
// americana añade el 00); la rapida una rueda corta con 0 y 00.
const casillas = computed(() => rueda.value.casillas ?? [])
const esAmericana = computed(() => rueda.value.codigo === 'americana')
const esTablero = computed(() => rueda.value.codigo !== 'rapida')
// Orden de la rueda europea (el 0 seguido del 32), que es solo visual.
const ORDEN_EUROPEA = ['0', '32', '15', '19', '4', '21', '2', '25', '17', '34', '6', '27', '13', '36', '11', '30', '8', '23', '10', '5', '24', '16', '33', '1', '20', '14', '31', '9', '22', '18', '29', '7', '28', '12', '35', '3', '26']
// Orden de la americana: el 0 y el 00 al inicio y despues 1 al 36.
const ORDEN_AMERICANA = ['0', '00', ...Array.from({ length: 36 }, (_, i) => String(i + 1))]
// Lo que se dibuja: la rueda corta se muestra en el orden de sus casillas.
const orden = computed(() => (rueda.value.codigo === 'rapida' ? casillas.value : esAmericana.value ? ORDEN_AMERICANA : ORDEN_EUROPEA))
const paso = computed(() => (Math.PI * 2) / Math.max(1, orden.value.length))

const canvas = ref<HTMLCanvasElement | null>(null)
type ApuestaFuera = 'dozen' | 'columna' | 'bajo' | 'alto' | 'par' | 'impar'
type TipoApuesta = 'pleno' | 'color' | ApuestaFuera
const tipo = ref<TipoApuesta>('pleno')
const apuesta = ref<string>('')
const numero = ref<string>('')
const color = ref<'rojo' | 'negro'>('rojo')
const rotacion = ref(0)
const girando = ref(false)
const resultadoMostrado = ref<any>(null)
const premioMostrado = ref(0)
let animacion = 0
let tmoGiro: number | null = null

const opciones = computed(() => {
  const r = rueda.value
  return [
    { tipo: 'pleno' as TipoApuesta, etiqueta: 'Pleno', mult: r.pagos[0]?.mult ?? 'x35' },
    { tipo: 'color' as TipoApuesta, etiqueta: 'Color', mult: r.pagos[1]?.mult ?? 'x2' },
    ...(r.apuestas ?? []).map((a) => ({ tipo: a.tipo as ApuestaFuera, etiqueta: a.etiqueta, mult: a.mult })),
  ]
})
const apuestaActual = computed(() => opciones.value.find((o) => o.tipo === tipo.value && o.etiqueta === apuesta.value) ?? opciones.value[0])
const esFuera = computed(() => tipo.value === 'dozen' || tipo.value === 'columna' || tipo.value === 'bajo' || tipo.value === 'alto' || tipo.value === 'par' || tipo.value === 'impar')
apuesta.value = ''

function colorDe(casilla: string): string {
  const c = colorDeCasilla(rueda.value, casilla)
  return c === 'rojo' ? '#b3242f' : c === 'verde' ? '#10b981' : '#14181f'
}

function columnaCasilla(n: number): 1 | 2 | 3 {
  return (((n - 1) % 3) + 1) as 1 | 2 | 3
}

function apuestaAcepta(a: { desde?: number; hasta?: number; columna?: 1 | 2 | 3; par?: boolean }, c: string): boolean {
  // El 0 y el 00 no pertenecen a docenas, columnas, bajo/alto, par/impar.
  if (c === '0' || c === '00') return false
  if (a.desde !== undefined && a.hasta !== undefined) {
    const n = Number(c)
    return Number.isFinite(n) && n >= a.desde && n <= a.hasta
  }
  if (a.columna !== undefined) return columnaCasilla(Number(c)) === a.columna
  if (a.par !== undefined) return (Number(c) % 2 === 0) === a.par
  return false
}

// Al cambiar de modalidad la rueda se puede achicar: el pleno elegido tiene que
// seguir existiendo en la rueda nueva.
watch(casillas, (cs) => {
  if (!cs.length) return
  if (!cs.includes(numero.value)) numero.value = ''
  apuesta.value = ''
})
watch(modalidad, () => {
  tipo.value = 'pleno'
  apuesta.value = ''
  numero.value = ''
})

function aclarar(hex: string, t: number): string {
  const n = parseInt(hex.slice(1), 16)
  const r = (n >> 16) & 255, g = (n >> 8) & 255, b = n & 255
  const mez = (c: number) => Math.round(c + (255 - c) * t)
  return `rgb(${mez(r)},${mez(g)},${mez(b)})`
}
function sombrear(hex: string, t: number): string {
  const n = parseInt(hex.slice(1), 16)
  const r = (n >> 16) & 255, g = (n >> 8) & 255, b = n & 255
  const mez = (c: number) => Math.round(c * (1 - t))
  return `rgb(${mez(r)},${mez(g)},${mez(b)})`
}

// Rueda realista: cuenco de madera y aro metalico fijos, rotor (casillas,
// separadores, numeros y cono) que gira, y bola de marfil en el carril.
function dibujar() {
  const cv = canvas.value
  if (!cv) return
  const ctx = cv.getContext('2d')!
  // El canvas se adapta al ancho real (moviles) y usa la densidad de pixeles
  // del dispositivo para que la rueda no se vea borrosa.
  const css = cv.clientWidth || 260
  const dpr = window.devicePixelRatio || 1
  const want = Math.round(css * dpr)
  if (cv.width !== want || cv.height !== want) {
    cv.width = want
    cv.height = want
  }
  const size = cv.width
  const C = size / 2
  const R = C - 4

  ctx.clearRect(0, 0, size, size)

  // ---- cuenco de madera (fijo)
  let g = ctx.createRadialGradient(C, C, R * 0.72, C, C, R)
  g.addColorStop(0, '#5a2f1c')
  g.addColorStop(1, '#22100a')
  ctx.beginPath(); ctx.arc(C, C, R, 0, Math.PI * 2); ctx.fillStyle = g; ctx.fill()

  ctx.save()
  ctx.beginPath(); ctx.arc(C, C, R - 1, 0, Math.PI * 2); ctx.clip()
  ctx.globalAlpha = 0.14
  for (let i = 0; i < 40; i++) {
    const rr = R * 0.74 + i * (R * 0.26 / 40)
    ctx.beginPath()
    ctx.arc(C, C, rr, i * 0.7, i * 0.7 + 2.4)
    ctx.strokeStyle = i % 2 ? '#7a452a' : '#3a1c10'
    ctx.lineWidth = 1 + (i % 3)
    ctx.stroke()
  }
  ctx.restore()
  ctx.globalAlpha = 1

  // ---- aro metalico (fijo)
  const rOut = R * 0.99
  const rIn = R * 0.855
  g = ctx.createLinearGradient(C - R, C - R, C + R, C + R)
  g.addColorStop(0, '#8a6a1f')
  g.addColorStop(0.35, '#f4e2a0')
  g.addColorStop(0.6, '#b8922f')
  g.addColorStop(1, '#5e4712')
  ctx.beginPath()
  ctx.arc(C, C, rOut, 0, Math.PI * 2)
  ctx.arc(C, C, rIn, 0, Math.PI * 2, true)
  ctx.fillStyle = g
  ctx.fill()
  ctx.beginPath()
  ctx.arc(C, C, (rOut + rIn) / 2, 0, Math.PI * 2)
  ctx.strokeStyle = 'rgba(255,236,170,.55)'
  ctx.lineWidth = Math.max(1.5, size * 0.006)
  ctx.stroke()

  // ---- rotor (gira)
  ctx.save()
  ctx.translate(C, C)
  ctx.rotate(rotacion.value)

  const rBol = R * 0.60
  const n = orden.value.length

  for (let i = 0; i < n; i++) {
    const casilla = orden.value[i]
    const a0 = i * paso.value - Math.PI / 2 - paso.value / 2
    const a1 = a0 + paso.value
    const base = colorDe(casilla)
    ctx.beginPath()
    ctx.arc(0, 0, rIn, a0, a1)
    ctx.arc(0, 0, rBol, a1, a0, true)
    ctx.closePath()
    const rg = ctx.createRadialGradient(0, 0, rBol, 0, 0, rIn)
    rg.addColorStop(0, sombrear(base, 0.45))
    rg.addColorStop(0.55, base)
    rg.addColorStop(1, aclarar(base, 0.18))
    ctx.fillStyle = rg
    ctx.fill()
  }

  // separadores dorados (en los bordes de las casillas, no en el centro)
  ctx.strokeStyle = '#d9b45c'
  ctx.lineWidth = Math.max(1.2, size * 0.005)
  for (let i = 0; i < n; i++) {
    const a = -Math.PI / 2 + i * paso.value - paso.value / 2
    ctx.beginPath()
    ctx.moveTo(Math.cos(a) * rBol, Math.sin(a) * rBol)
    ctx.lineTo(Math.cos(a) * rIn, Math.sin(a) * rIn)
    ctx.stroke()
  }

  // numeros de las casillas
  ctx.fillStyle = '#f4f1e8'
  ctx.font = `700 ${Math.max(8, Math.round(size * 0.042))}px ui-sans-serif, system-ui`
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  for (let i = 0; i < n; i++) {
    const a = -Math.PI / 2 + i * paso.value
    const rr = (rIn + rBol) / 2
    ctx.save()
    ctx.rotate(a)
    ctx.translate(rr, 0)
    ctx.rotate(Math.PI / 2)
    ctx.fillText(orden.value[i], 0, 0)
    ctx.restore()
  }

  // cono central
  g = ctx.createRadialGradient(-R * 0.14, -R * 0.18, 4, 0, 0, rBol)
  g.addColorStop(0, '#8a4a2c')
  g.addColorStop(0.55, '#4a2415')
  g.addColorStop(1, '#1d0d07')
  ctx.beginPath(); ctx.arc(0, 0, rBol, 0, Math.PI * 2); ctx.fillStyle = g; ctx.fill()
  ctx.beginPath()
  ctx.arc(0, 0, rBol * 0.99, 0, Math.PI * 2)
  ctx.strokeStyle = 'rgba(255,236,170,.4)'
  ctx.lineWidth = Math.max(1, size * 0.004)
  ctx.stroke()

  // husillo
  g = ctx.createLinearGradient(-size * 0.02, -size * 0.11, size * 0.02, size * 0.05)
  g.addColorStop(0, '#f4e2a0')
  g.addColorStop(0.5, '#b8922f')
  g.addColorStop(1, '#5e4712')
  ctx.beginPath()
  ctx.moveTo(0, -R * 0.235)
  ctx.quadraticCurveTo(R * 0.14, -R * 0.05, R * 0.08, R * 0.11)
  ctx.lineTo(-R * 0.08, R * 0.11)
  ctx.quadraticCurveTo(-R * 0.14, -R * 0.05, 0, -R * 0.235)
  ctx.fillStyle = g
  ctx.fill()

  ctx.restore()

  // ---- bola de marfil en el carril exterior (fija, marca la casilla ganadora)
  const rb = Math.max(4, size * 0.024)
  const bx = C
  const by = C - R * 0.92
  ctx.beginPath()
  ctx.ellipse(bx + rb * 0.35, by + rb * 0.45, rb, rb * 0.9, 0, 0, Math.PI * 2)
  ctx.fillStyle = 'rgba(0,0,0,.35)'
  ctx.fill()
  g = ctx.createRadialGradient(bx - rb * 0.3, by - rb * 0.35, 1, bx, by, rb)
  g.addColorStop(0, '#ffffff')
  g.addColorStop(0.45, '#f0e9d6')
  g.addColorStop(1, '#8d8574')
  ctx.beginPath(); ctx.arc(bx, by, rb, 0, Math.PI * 2); ctx.fillStyle = g; ctx.fill()

  // ---- luz superior
  g = ctx.createRadialGradient(C - R * 0.35, C - R * 0.45, 10, C, C, R * 1.15)
  g.addColorStop(0, 'rgba(255,255,255,.18)')
  g.addColorStop(0.45, 'rgba(255,255,255,.05)')
  g.addColorStop(1, 'rgba(0,0,0,.28)')
  ctx.beginPath(); ctx.arc(C, C, R, 0, Math.PI * 2); ctx.fillStyle = g; ctx.fill()
}

function anguloFinal(casilla: string): number {
  const indice = orden.value.indexOf(casilla)
  // La casilla tiene que quedar bajo la bola (arriba, -PI/2). El centro de la
  // casilla i en el rotor es `-PI/2 + i*paso`, asi que el giro necesario es
  // exactamente `-i*paso`. (Antes sobraba un -PI/2 y la casilla quedaba ~90° corrida.)
  const base = -indice * paso.value
  const dosPI = Math.PI * 2
  // CLAVE: la rotacion es acumulativa y nunca se normaliza. Si el destino se
  // calcula contra ella con un `while`, despues de la primera jugada el delta
  // tiende a cero y la rueda gira cada vez mas lento (el sintoma de Peter).
  // Por eso se mide el desfasaje modular y se suman siempre 4-5 vueltas enteras
  // hacia adelante, sin importar cuanto se haya girado antes.
  const resto = (((rotacion.value - base) % dosPI) + dosPI) % dosPI
  const vueltas = 4 + Math.floor(Math.random() * 2)
  return rotacion.value + (dosPI - resto) + vueltas * dosPI
}

function animar(hasta: number, onDone?: () => void) {
  if (animacion) window.cancelAnimationFrame(animacion)
  if (tmoGiro) window.clearTimeout(tmoGiro)
  const desde = rotacion.value
  const inicio = performance.now()
  const duracion = 3400
  girando.value = true

  // Seguridad: si requestAnimationFrame se pausa (pestania en segundo plano),
  // la ruleta se queda girando. Se garantiza el estado final.
  tmoGiro = window.setTimeout(() => {
    window.cancelAnimationFrame(animacion)
    rotacion.value = hasta
    dibujar()
    girando.value = false
    onDone?.()
  }, duracion + 300)

  const pasoAnim = (ahora: number) => {
    const t = Math.min(1, (ahora - inicio) / duracion)
    const eased = 1 - Math.pow(1 - t, 3)
    rotacion.value = desde + (hasta - desde) * eased
    dibujar()
    if (t < 1) {
      animacion = requestAnimationFrame(pasoAnim)
    } else {
      if (tmoGiro) window.clearTimeout(tmoGiro)
      tmoGiro = null
      girando.value = false
      onDone?.()
    }
  }
  animacion = requestAnimationFrame(pasoAnim)
}

watch(
  () => props.resultado,
  async (r) => {
    if (!r) {
      // Sin resultado no hay panel: evita que una ronda antigua sobreviva.
      resultadoMostrado.value = null
      premioMostrado.value = 0
      return
    }
    // El resultado no se pinta hasta que la rueda termina el giro: así el
    // jugador nunca ve "5 rojo" mientras la ruleta todavía gira.
    resultadoMostrado.value = null
    premioMostrado.value = 0
    await nextTick()
    reproducir('giro')
    animar(anguloFinal(String(r.casilla ?? r.numero)), () => {
      resultadoMostrado.value = r
      premioMostrado.value = props.premio ?? 0
    })
  },
)

watch(
  () => props.premio,
  (p) => {
    if (resultadoMostrado.value) premioMostrado.value = p ?? 0
  },
)

// Al empezar una nueva jugada se limpia el resultado anterior antes de que
// llegue la respuesta: no se deja una ronda vieja visible mientras gira la rueda.
watch(() => props.cargando, (cargando) => {
  if (cargando) {
    resultadoMostrado.value = null
    premioMostrado.value = 0
  }
})

onUnmounted(() => {
  if (animacion) window.cancelAnimationFrame(animacion)
  if (tmoGiro) window.clearTimeout(tmoGiro)
})

// La rueda se redibuja al cambiar de modalidad y en cada apertura.
watch([orden, rotacion], dibujar)
onMounted(() => dibujar())

function elegirModalidad(codigo: string) {
  const cfg = modalidadPorCodigo(JUEGO, codigo)
  modalidad.value = codigo
  tipo.value = 'pleno'
  apuesta.value = ''
  numero.value = cfg.casillas?.[0] ?? '0'
  reproducir('tecla')
}

function elegirApuesta(o: { tipo: TipoApuesta; etiqueta: string }) {
  if (o.tipo === 'pleno') {
    tipo.value = 'pleno'
    apuesta.value = ''
    numero.value = ''
  } else if (o.tipo === 'color') {
    tipo.value = 'color'
    apuesta.value = ''
  } else {
    tipo.value = o.tipo
    apuesta.value = o.etiqueta
  }
  reproducir('tecla')
}

function elegirCasilla(c: string) {
  // Si se estaba en una apuesta de fuera, tocar un número pasa a pleno.
  if (esFuera.value) {
    tipo.value = 'pleno'
    apuesta.value = ''
  }
  if (tipo.value === 'color') {
    const col = colorDeCasilla(rueda.value, c)
    if (col === 'verde') return
    color.value = col
  } else {
    numero.value = c
  }
  reproducir('tecla')
}

function casillaClase(c: string) {
  if (!casillas.value.includes(c)) return {}
  const col = colorDeCasilla(rueda.value, c)
  let activa = false
  if (tipo.value === 'pleno') activa = numero.value === c
  else if (tipo.value === 'color') activa = col !== 'verde' && color.value === col
  else activa = apuestaAcepta(apuestaActual.value as any, c)
  return {
    rojo: col === 'rojo',
    negro: col === 'negro',
    verde: col === 'verde',
    activa,
  }
}

function jugar() {
  if (tipo.value === 'pleno') {
    if (!numero.value) return
    // El backend espera el indice de la casilla en la rueda (0 -> "0", 1 -> "00"
    // en la rapida), no la etiqueta. La etiqueta solo se usa para mostrar y
    // para marcar la seleccion.
    const indice = (rueda.value?.casillas ?? []).indexOf(numero.value)
    if (indice < 0) return
    // Sin resultado previo: la rueda no arranca con un "acierto" de la ronda
    // anterior colgando encima.
    resultadoMostrado.value = null
    premioMostrado.value = 0
    emit('jugar', { tipo: 'pleno', numero: indice, modalidad: modalidad.value })
  } else if (tipo.value === 'color') {
    resultadoMostrado.value = null
    premioMostrado.value = 0
    emit('jugar', { tipo: 'color', color: color.value, modalidad: modalidad.value })
  } else {
    // Apuestas de fuera: el backend valida la etiqueta y el rango de casillas.
    resultadoMostrado.value = null
    premioMostrado.value = 0
    emit('jugar', { tipo: tipo.value, numero: apuesta.value, modalidad: modalidad.value })
  }
}
</script>

<template>
  <div class="ruleta">
    <div class="cabecera">
      <div class="modalidades">
        <button
          v-for="m in modalidades"
          :key="m.codigo"
          class="chip"
          :class="{ activa: modalidad === m.codigo }"
          @click="elegirModalidad(m.codigo)"
        >
          {{ m.nombre }}
        </button>
      </div>
      <p class="regla">{{ rueda.descripcion }}</p>
    </div>

    <div class="ruleta-cuerpo">
      <div class="pilar-izq">
        <div class="lienzo">
          <canvas ref="canvas" width="260" height="260" />
        </div>
        <div class="pila-resultado">
          <div v-if="resultadoMostrado && !girando" class="resultado" :class="{ gana: premioMostrado > 0 }" role="status" aria-live="polite">
            <span
              class="n"
              :class="{ 'resalta-ganador': premioMostrado > 0 }"
              :style="{ background: resultadoMostrado.color === 'verde' ? '#10b981' : resultadoMostrado.color === 'rojo' ? '#b3242f' : '#14181f' }"
            >
              {{ resultadoMostrado.casilla ?? resultadoMostrado.numero }}
            </span>
            <span class="c">{{ resultadoMostrado.color }}</span>
            <span class="sep" aria-hidden="true">·</span>
            <strong v-if="premioMostrado > 0">{{ colones(premioMostrado) }}</strong>
            <span v-else class="neutro">Sin acierto</span>
          </div>
        </div>
      </div>

      <div class="panel-der">
        <div class="modo">
          <button
            v-for="o in opciones"
            :key="o.tipo + ':' + o.etiqueta"
            class="chip"
            :class="{ activa: tipo === o.tipo && (o.tipo === 'pleno' || o.tipo === 'color' || apuesta === o.etiqueta) }"
            @click="elegirApuesta(o)"
          >{{ o.etiqueta }} {{ o.mult }}</button>
        </div>
      </div>
    </div>

    <div class="selector">
      <p class="etiqueta">
        {{ tipo === 'pleno' ? 'Elige el número' : tipo === 'color' ? 'Elige el color' : 'Apuesta de fuera (toca un número para cambiar a pleno)' }}
      </p>
      <div
        class="rejilla"
        :class="{ tablero: esTablero, rapida: !esTablero, americana: esAmericana }"
      >
        <template v-if="esAmericana">
          <button
            class="casilla"
            :class="casillaClase('0')"
            type="button"
            :disabled="tipo === 'color'"
            @click="elegirCasilla('0')"
          >0</button>
          <button
            class="casilla"
            :class="casillaClase('00')"
            type="button"
            :disabled="tipo === 'color'"
            @click="elegirCasilla('00')"
          >00</button>
          <button
            v-for="n in 36"
            :key="n"
            class="casilla"
            :class="casillaClase(String(n))"
            :disabled="tipo === 'color' && colorDeCasilla(rueda, String(n)) === 'verde'"
            type="button"
            @click="elegirCasilla(String(n))"
          >{{ n }}</button>
        </template>
        <template v-else-if="esTablero">
          <button
            class="casilla"
            :class="casillaClase('0')"
            type="button"
            :disabled="tipo === 'color'"
            @click="elegirCasilla('0')"
          >0</button>
          <button
            v-for="n in 36"
            :key="n"
            class="casilla"
            :class="casillaClase(String(n))"
            :disabled="tipo === 'color' && colorDeCasilla(rueda, String(n)) === 'verde'"
            type="button"
            @click="elegirCasilla(String(n))"
          >{{ n }}</button>
        </template>
        <template v-else>
          <button
            v-for="c in casillas"
            :key="c"
            class="casilla"
            :class="casillaClase(c)"
            :disabled="tipo === 'color' && colorDeCasilla(rueda, c) === 'verde'"
            type="button"
            @click="elegirCasilla(c)"
          >{{ c }}</button>
        </template>
      </div>
    </div>

    <div class="pie">
      <div class="paytable">
        <span v-for="p in rueda.pagos" :key="p.etiqueta">{{ p.etiqueta }} {{ p.mult }}</span>
        <span v-for="a in rueda.apuestas ?? []" :key="a.etiqueta">{{ a.etiqueta }} {{ a.mult }}</span>
      </div>
      <button
        class="btn btn-primary btn-block"
        :disabled="cargando || girando || (tipo === 'pleno' && !numero)"
        @click="jugar"
      >
        {{ cargando || girando ? 'Girando…' : 'Girar la ruleta' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.ruleta {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: center;
}

.cabecera {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.modalidades { display: flex; gap: 8px; flex-wrap: wrap; justify-content: center; }
.regla { margin: 0; font-size: 12px; color: var(--faint); text-align: center; line-height: 1.35; }

.ruleta-cuerpo {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(240px, 0.9fr) minmax(0, 1.1fr);
  gap: 16px;
  align-items: center;
}

.pilar-izq { width: 100%; display: flex; flex-direction: column; align-items: center; gap: 10px; min-width: 0; }
.lienzo { width: min(300px, 100%); aspect-ratio: 1 / 1; margin: 0 auto; }
.lienzo canvas { display: block; width: 100%; height: 100%; }

/* Reserva la altura del resultado: no mueve el tablero al aparecer. */
.pila-resultado { width: 100%; display: flex; justify-content: center; min-height: 44px; }

.resultado {
  width: 100%;
  max-width: 340px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 7px 10px;
  border-radius: 10px;
  border: 1px solid var(--border-soft);
  background: var(--surface);
  color: var(--text);
  font-size: 13px;
  animation: resultado-entrar .18s ease-out;
}
@keyframes resultado-entrar {
  from { opacity: 0; transform: translateY(3px); }
  to { opacity: 1; transform: none; }
}
@media (prefers-reduced-motion: reduce) {
  .resultado { animation: none; }
}
.resultado .n {
  min-width: 30px;
  height: 30px;
  padding: 0 6px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  color: #fff;
  font-weight: 800;
}
.resultado .c { color: var(--text); text-transform: capitalize; }
.resultado .sep { color: var(--faint); }
.resultado strong { color: var(--gold); font-size: 16px; }
.resultado.gana { color: var(--prim-2); border-color: rgba(52, 211, 153, .4); }
.resultado .neutro { color: var(--muted); }

.panel-der { min-width: 0; }
.modo { display: flex; gap: 8px; flex-wrap: wrap; }
.chip { padding: 6px 12px; border-radius: 999px; border: 1px solid var(--border-soft); background: var(--surface); color: var(--muted); cursor: pointer; font-size: 12px; }
.chip.activa { border-color: var(--prim); color: var(--prim-2); background: var(--prim-dim); }

.selector { display: flex; flex-direction: column; gap: 8px; align-items: center; width: 100%; }
.etiqueta { margin: 0; font-size: 11px; color: var(--faint); text-align: center; }
.rejilla { width: min(420px, 92vw); display: grid; gap: 3px; }

/* Tablero clasico: el 0 en una columna propia que recorre las 12 filas y
   los numeros 1-36 en tres columnas. En rapida, cinco columnas y diez
   casillas (dos filas). */
.rejilla.tablero,
.rejilla.americana {
  grid-template-columns: minmax(36px, auto) repeat(3, minmax(0, 1fr));
  grid-auto-rows: 34px;
}
/* Americana: dos casillas verdes (0 y 00) en la primera columna. */
.rejilla.americana > .casilla:first-child,
.rejilla.americana > .casilla:nth-child(2) {
  grid-column: 1;
  grid-row: span 6;
  min-width: 36px;
}
.rejilla.rapida {
  width: min(560px, 100%);
  grid-template-columns: repeat(5, minmax(0, 1fr));
  grid-auto-rows: clamp(40px, 5vw, 56px);
}
.rejilla.rapida > .casilla {
  aspect-ratio: auto;
  min-height: 0;
}
.rejilla.tablero > .casilla,
.rejilla.americana > .casilla {
  aspect-ratio: auto;
  min-height: 0;
}
.rejilla.tablero > .casilla:first-child {
  grid-row: span 12;
  min-width: 36px;
}

.casilla {
  min-height: 22px;
  display: grid;
  place-items: center;
  padding: 0;
  border: 1px solid var(--border-soft);
  border-radius: 4px;
  background: #0b0f16;
  color: var(--text);
  font-size: clamp(8px, 2.8vw, 11px);
  font-weight: 800;
  line-height: 1;
  cursor: pointer;
}
.casilla.rojo { background: #b3242f; border-color: #d94b55; color: #fff; }
.casilla.negro { background: #14181f; border-color: #2b3240; color: #fff; }
.casilla.verde { background: #10b981; border-color: #34d399; color: #04120c; }
.casilla.activa { outline: 2px solid var(--gold); outline-offset: -1px; box-shadow: 0 0 10px rgba(244, 226, 160, .25); }
.casilla:disabled { opacity: .35; cursor: not-allowed; }

.pie {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.paytable { display: flex; justify-content: center; gap: 12px; flex-wrap: wrap; font-size: 11px; color: var(--faint); }
.pie .btn { width: min(420px, 100%); }

@media (max-width: 720px) {
  .ruleta-cuerpo { grid-template-columns: 1fr; }
  .pilar-izq { order: -1; }
  .lienzo { width: min(260px, 70vw); }
  .rejilla.tablero,
  .rejilla.americana {
    grid-template-columns: minmax(32px, auto) repeat(3, minmax(0, 1fr));
    grid-auto-rows: clamp(30px, 5vw, 38px);
  }
  .rejilla.rapida { grid-template-columns: repeat(5, minmax(0, 1fr)); }
}
</style>
