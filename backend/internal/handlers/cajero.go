package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"loteria-backend/internal/models"
)

// CajeroHandler gestiona las solicitudes de deposito y retiro por SINPE MOVIL.
// El jugador solo crea y consulta sus solicitudes; ninguna operacion toca el
// saldo hasta que un admin o agente la revise y la apruebe manualmente.
type CajeroHandler struct {
	db *gorm.DB
}

func NewCajeroHandler(db *gorm.DB) *CajeroHandler { return &CajeroHandler{db: db} }

const (
	cajeroPendiente    = "pendiente"
	cajeroAprobada     = "aprobada"
	cajeroRechazada    = "rechazada"
	medioSinpeMovil    = "sinpe_movil"
	medioTransferencia = "transferencia"
	medioEfectivo      = "efectivo"
)

type cajeroRequest struct {
	Tipo                string `json:"tipo" binding:"required"`
	Monto               int64  `json:"monto" binding:"required,min=1"`
	Medio               string `json:"medio" binding:"required"`
	Comprobante         string `json:"comprobante"`
	NumeroTransferencia string `json:"numero_transferencia"`
}

// Solicitar crea una solicitud pendiente. No mueve saldo: el dinero del deposito
// o el retiro solo se aplica cuando el operador confirma la comprobacion en la
// cuenta del banco.
func (h *CajeroHandler) Solicitar(c *gin.Context) {
	userID := c.GetUint("userID")
	var req cajeroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos invalidos: " + err.Error()})
		return
	}
	req.Tipo = strings.ToLower(strings.TrimSpace(req.Tipo))
	req.Medio = strings.ToLower(strings.TrimSpace(req.Medio))
	if req.Tipo != "deposito" && req.Tipo != "retiro" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tipo debe ser deposito o retiro"})
		return
	}
	// Los depositos se hacen por SINPE MOVIL. Los retiros pueden ir por la
	// misma via elegida por el jugador o por la que defina el agente/admin.
	switch req.Tipo {
	case "deposito":
		if req.Medio != medioSinpeMovil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "el deposito debe hacerse por SINPE MOVIL"})
			return
		}
		if strings.TrimSpace(req.Comprobante) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "el comprobante de SINPE MOVIL es obligatorio"})
			return
		}
		// Respeta los limites depositantes; el jugador no puede cambiarlos.
		if excede, disponible, motivo := EvaluarDeposito(h.db, userID, req.Monto); excede {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":      "tu limite " + motivo + " de deposito se excederia",
				"disponible": disponible,
				"motivo":     motivo,
			})
			return
		}
	case "retiro":
		if req.Medio != medioSinpeMovil && req.Medio != medioTransferencia && req.Medio != medioEfectivo {
			c.JSON(http.StatusBadRequest, gin.H{"error": "medio de retiro no permitido"})
			return
		}
	}

	solicitud := models.SolicitudCajero{
		UserID:              userID,
		Tipo:                req.Tipo,
		Monto:               req.Monto,
		Medio:               req.Medio,
		Comprobante:         strings.TrimSpace(req.Comprobante),
		NumeroTransferencia: strings.TrimSpace(req.NumeroTransferencia),
		Estado:              cajeroPendiente,
	}
	if err := h.db.Create(&solicitud).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo registrar la solicitud"})
		return
	}
	c.JSON(http.StatusCreated, solicitud)
}

// Misas devuelve las solicitudes del jugador, de mas reciente a mas antigua.
func (h *CajeroHandler) Misas(c *gin.Context) {
	userID := c.GetUint("userID")
	var list []models.SolicitudCajero
	if err := h.db.Where("user_id = ?", userID).Order("created_at desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron cargar las solicitudes"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// Pendientes lista las solicitudes aprobadas/rechazadas para operadores.
// Acepta ?estado=pendiente (por defecto) o ?estado=todas.
func (h *CajeroHandler) Pendientes(c *gin.Context) {
	if !rolOperador(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo admin o agente puede consultar las solicitudes"})
		return
	}
	q := h.db.Model(&models.SolicitudCajero{})
	if estado := c.Query("estado"); estado != "" && estado != "todas" {
		q = q.Where("estado = ?", estado)
	}
	var list []models.SolicitudCajero
	if err := q.Order("created_at asc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron cargar las solicitudes"})
		return
	}
	h.anotarJugadores(list)
	c.JSON(http.StatusOK, list)
}

// aprobar aplica el movimiento de saldo. Para un retiro se verifica saldo antes
// de descontar; para un deposito se acredita.
func (h *CajeroHandler) Aprobar(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}
	operador := c.GetUint("userID")
	if !rolOperador(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo un admin o agente puede aprobar solicitudes"})
		return
	}
	ahora := time.Now()

	var solicitud models.SolicitudCajero
	if err := h.db.First(&solicitud, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "solicitud no encontrada"})
		return
	}
	if solicitud.Estado != cajeroPendiente {
		c.JSON(http.StatusConflict, gin.H{"error": "la solicitud ya no esta pendiente"})
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		// Bloquea la fila para que dos aprobaciones simultaneas no apliquen dos veces.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&solicitud, id).Error; err != nil {
			return err
		}
		if solicitud.Estado != cajeroPendiente {
			return ErrCajeroYaResuelta
		}

		actualizar := map[string]any{
			"estado":       cajeroAprobada,
			"revisado_por": &operador,
			"revisado_en":  &ahora,
			"motivo":       "",
		}
		if solicitud.Tipo == "retiro" {
			var user models.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&user, solicitud.UserID).Error; err != nil {
				return err
			}
			if user.Saldo < solicitud.Monto {
				return ErrCajeroSaldoInsuficiente
			}
			if err := tx.Model(&models.User{}).
				Where("id = ?", solicitud.UserID).
				Update("saldo", gorm.Expr("saldo - ?", solicitud.Monto)).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.Movimiento{
				UserID:      solicitud.UserID,
				Tipo:        models.MovRetiro,
				Monto:       -solicitud.Monto,
				Descripcion: "Retiro por " + solicitud.Medio + " (solicitud #" + strconv.FormatUint(id, 10) + ")",
			}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&models.User{}).
				Where("id = ?", solicitud.UserID).
				Update("saldo", gorm.Expr("saldo + ?", solicitud.Monto)).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.Movimiento{
				UserID:      solicitud.UserID,
				Tipo:        models.MovRecarga,
				Monto:       solicitud.Monto,
				Descripcion: "Recarga por " + solicitud.Medio + " (solicitud #" + strconv.FormatUint(id, 10) + ")",
			}).Error; err != nil {
				return err
			}
		}
		res := tx.Model(&models.SolicitudCajero{}).Where("id = ? AND estado = ?", id, cajeroPendiente).
			Updates(actualizar)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrCajeroYaResuelta
		}
		return nil
	})
	if err != nil {
		if err == ErrCajeroYaResuelta || err == ErrCajeroSaldoInsuficiente {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo aprobar la solicitud"})
		return
	}

	RegistrarAuditoria(h.db, c, operador, "cajero.aprobar", "solicitud_cajero",
		strconv.FormatUint(id, 10),
		"solicitud #"+strconv.FormatUint(id, 10)+" "+solicitud.Tipo+" "+strconv.FormatInt(solicitud.Monto, 10))
	var actualizado models.SolicitudCajero
	_ = h.db.First(&actualizado, id)
	c.JSON(http.StatusOK, actualizado)
}

// Actualizar permite al agente o admin definir la vía final de un retiro pendiente.
func (h *CajeroHandler) Actualizar(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}
	var req struct {
		Medio string `json:"medio" binding:"required,min=2,max=80"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "se requiere un medio valido"})
		return
	}
	if !rolOperador(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo un admin o agente puede actualizar solicitudes"})
		return
	}
	ahora := time.Now()
	revisadoPor := c.GetUint("userID")
	result := h.db.Model(&models.SolicitudCajero{}).
		Where("id = ? AND estado = ? AND tipo = ?", id, cajeroPendiente, "retiro").
		Updates(map[string]any{
			"medio":        strings.TrimSpace(req.Medio),
			"revisado_por": &revisadoPor,
			"revisado_en":  &ahora,
		})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo actualizar la solicitud"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "la solicitud ya no esta pendiente"})
		return
	}
	RegistrarAuditoria(h.db, c, c.GetUint("userID"), "cajero.actualizar_medio", "solicitud_cajero",
		strconv.FormatUint(id, 10), "medio: "+strings.TrimSpace(req.Medio))
	var actualizado models.SolicitudCajero
	_ = h.db.First(&actualizado, id)
	c.JSON(http.StatusOK, actualizado)
}

// Rechazar deja la solicitud rechazada con motivo; no toca el saldo.
func (h *CajeroHandler) Rechazar(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalido"})
		return
	}
	var req struct {
		Motivo string `json:"motivo" binding:"required,min=3"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "se requiere un motivo (minimo 3 caracteres)"})
		return
	}
	operador := c.GetUint("userID")
	if !rolOperador(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo un admin o agente puede rechazar solicitudes"})
		return
	}
	ahora := time.Now()
	revisadoPor := operador
	result := h.db.Model(&models.SolicitudCajero{}).
		Where("id = ? AND estado = ?", id, cajeroPendiente).
		Updates(map[string]any{
			"estado":       cajeroRechazada,
			"revisado_por": &revisadoPor,
			"revisado_en":  &ahora,
			"motivo":       strings.TrimSpace(req.Motivo),
		})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo registrar el rechazo"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "la solicitud ya no esta pendiente"})
		return
	}
	RegistrarAuditoria(h.db, c, operador, "cajero.rechazar", "solicitud_cajero",
		strconv.FormatUint(id, 10), "motivo: "+strings.TrimSpace(req.Motivo))
	var actualizado models.SolicitudCajero
	_ = h.db.First(&actualizado, id)
	c.JSON(http.StatusOK, actualizado)
}

func (h *CajeroHandler) anotarJugadores(list []models.SolicitudCajero) {
	ids := make([]uint, 0, len(list))
	for _, s := range list {
		ids = append(ids, s.UserID)
	}
	if len(ids) == 0 {
		return
	}
	var users []models.User
	if err := h.db.Where("id IN ?", ids).Find(&users).Error; err != nil {
		return
	}
	nombres := map[uint]string{}
	for _, u := range users {
		nombres[u.ID] = u.Nombre
	}
	for i := range list {
		list[i].Jugador = nombres[list[i].UserID]
	}
}

var (
	ErrCajeroYaResuelta        = errors.New("la solicitud ya no esta pendiente")
	ErrCajeroSaldoInsuficiente = errors.New("saldo insuficiente para el retiro")
)
