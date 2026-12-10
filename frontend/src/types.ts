export type Rol = 'cliente' | 'agente' | 'admin'
export type TipoJuego = 'loteria' | 'quiniela'
export type EstadoSorteo = 'abierto' | 'cerrado' | 'pagado'
export type EstadoApuesta = 'pendiente' | 'ganadora' | 'perdedora' | 'pagada'

export interface User {
  id: number
  nombre: string
  email: string
  rol: Rol
  telefono: string
  saldo: number
  bono: number
  tipo_documento?: string
  numero_documento?: string
  documento_verificado?: boolean
  fecha_nacimiento?: string | null
  autoexcluido_hasta?: string | null
  tiene_foto?: boolean
  tema_casino?: string
  tema_app?: string
  created_at: string
}

// ---------------- Cumplimiento (juego responsable y fiscalizacion) ----------

export interface Limites {
  user_id: number
  deposito_diario: number
  deposito_semanal: number
  deposito_mensual: number
  gasto_diario: number
  gasto_semanal: number
  gasto_mensual: number
  actualizado_en: string
}

export interface SolicitudCajero {
  id: number
  usuario_id: number
  tipo: string
  monto: number
  medio: string
  comprobante: string
  estado: string
  revisado_por: number | null
  revisado_en: string | null
  motivo: string
  creado_en: string
  actualizado_en: string
  usuario?: { id: number; nombre: string; email: string }
}

export interface AuditEntry {
  id: number
  actor_id: number
  actor_nombre: string
  accion: string
  entidad: string
  entidad_id: string
  detalle: string
  ip: string
  request_id?: string
  created_at: string
}

export const TIPOS_DOCUMENTO: Record<string, string> = {
  CEDULA_FISICA: 'Cédula física',
  CEDULA_JURIDICA: 'Cédula jurídica',
  DIMEX: 'DIMEX',
  PASAPORTE: 'Pasaporte',
  CONSUMIDOR_FINAL: 'Consumidor final (sin documento)',
}

export interface Loteria {
  id: number
  codigo: string
  nombre: string
  tipo: TipoJuego
  descripcion: string
  costo_numero: number
  longitud_num: number
  max_numeros: number
  multiplicador: number
  tabla_premios?: string
  activa: boolean
}

export interface Sorteo {
  id: number
  loteria_id: number
  titulo: string
  fecha: string
  estado: EstadoSorteo
  numeros_ganadores: number[]
  created_at: string
  loteria?: Loteria
}

export interface Apuesta {
	id: number
	user_id: number
	sorteo_id: number
	boleto_tapado?: boolean
	numeros: number[]
	monto: number
  estado: EstadoApuesta
  aciertos: number
  premio: number
  created_at: string
  sorteo?: Sorteo
}

export interface Dashboard {
  saldo: number
  bono: number
  pendiente: number
  premios: number
  total_apostado: number
  apuestas_activas: number
  ultimas_apuestas: Apuesta[]
}

export interface Movimiento {
  id: number
  user_id: number
  tipo: string
  monto: number
  descripcion: string
  created_at: string
}

export interface Resumen {
  por_loteria: {
    loteria_id: number
    nombre: string
    tipo: TipoJuego
    apostado: number
    premios: number
    apuestas: number
    sorteos: number
  }[]
  total_apostado: number
  total_premios: number
  total_apuestas: number
  loterias_activas: number
  usuarios: number
}

// ---------------- Mini casino ----------------

export interface ModalidadCatalogo {
  codigo: string
  nombre: string
  descripcion: string
  pagos: { etiqueta: string; mult: string }[]
  // Mayor multiplicador que puede pagar la modalidad (el hilo en racha x6,
  // el alto en racha x4, etc.).
  mult_max: number
}

export interface CasinoGame {
  codigo: string
  nombre: string
  descripcion: string
  min_apuesta: number
  max_apuesta: number
  rtp: number
  // RTP medido jugando al azar (sin estrategia). 0 = no aplica: el juego es de
  // azar puro y se muestra con un solo RTP.
  rtp_casual: number
  max_multiplicador: number
  max_premio: number
  apuesta_max?: number
  orden: number
  activo: boolean
  limite_diario: number
  modalidades?: ModalidadCatalogo[]
}

export interface CasinoStats {
  juego: string
  jugadas: number
  apostado: number
  premios: number
  beneficio: number
}

export interface CasinoRound {
  id: number
  // Fuente de la jugada: casino_rondas, bingo_rondas, gemas_rondas,
  // casino_blackjack, domino_rondas, ajedrez_rondas, backgammon_rondas o
  // tetris_rondas. Define a que endpoint de verificacion se despacha.
  source?: string
  game: string
  nombre?: string
  monto: number
  multiplicador: number
  premio: number
  puntos?: number // gemas
  lineas?: number // bingo
  cartones?: number // bingo
  movimientos?: number // gemas
  estado?: string
  client_seed: string
  server_seed_hash: string
  nonce: number
  resultado: any
  created_at: string
}

export interface PlayResponse {
  saldo: number
  premio: number
  multiplicador: number
  resultado: any
  server_seed_hash: string
  nonce: number
  ronda_id: number
}

export interface SemillaResponse {
  hash: string
  nonce: number
  client_seed: string
}

// ---------------- Accesos por paquete y por jugador ----------------

export type AmbitoAcceso = 'global' | 'grupo' | 'usuario'
export type TipoContenido = 'juego' | 'loteria' | 'rifa'

export interface GrupoJugadores {
  id: number
  nombre: string
  descripcion: string
  miembros?: number
  created_at: string
}

export interface AccesoContenido {
  id: number
  ambito: AmbitoAcceso
  ambito_id: number
  tipo: TipoContenido
  codigo: string
  activo: boolean
  ambito_nombre?: string
  contenido_nombre?: string
  created_at: string
}
