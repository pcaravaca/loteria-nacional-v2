package handlers

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"loteria-backend/internal/config"
	"loteria-backend/internal/impresion"
	"loteria-backend/internal/models"
)

type ApuestasHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewApuestasHandler(db *gorm.DB, cfg *config.Config) *ApuestasHandler {
	return &ApuestasHandler{db: db, cfg: cfg}
}

type crearApuestaRequest struct {
	SorteoID     uint  `json:"sorteo_id" binding:"required"`
	Numeros      []int `json:"numeros" binding:"dive,min=0"`
	BoletoTapado bool  `json:"boleto_tapado"`
}

func (h *ApuestasHandler) Crear(c *gin.Context) {
	var req crearApuestaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos invalidos: " + err.Error()})
		return
	}

	if !req.BoletoTapado && len(req.Numeros) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "elige al menos un numero"})
		return
	}

	userID := c.GetUint("userID")

	var sorteo models.Sorteo
	if err := h.db.Preload("Loteria").First(&sorteo, req.SorteoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sorteo no encontrado"})
		return
	}
	if sorteo.Estado != models.SorteoAbierto {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el sorteo no esta abierto"})
		return
	}
	// El acceso por paquete o por jugador manda sobre el sorteo: si la loteria
	// esta apagada para esta cuenta, no se puede apostar aunque el sorteo siga
	// abierto (403 claro, no alcanza con ocultarlo en la web).
	if !ExigirAcceso(c, h.db, userID, models.ContenidoLoteria, sorteo.Loteria.Codigo) {
		return
	}

	max := 1
	for i := 0; i < sorteo.Loteria.LongitudNum; i++ {
		max *= 10
	}
	numeros := req.Numeros
	if req.BoletoTapado {
		if sorteo.Loteria.MaxNumeros < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "esta loteria no permite boletos tapados"})
			return
		}
		numeros = []int{numeroAleatorio(max)}
	}
	if len(numeros) != uniqCount(numeros) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "los numeros no pueden repetirse"})
		return
	}
	for _, n := range numeros {
		if n >= max {
			c.JSON(http.StatusBadRequest, gin.H{"error": "cada numero debe tener a lo sumo " + strconv.Itoa(sorteo.Loteria.LongitudNum) + " digitos"})
			return
		}
	}
	if len(numeros) > sorteo.Loteria.MaxNumeros {
		c.JSON(http.StatusBadRequest, gin.H{"error": "puedes jugar a lo sumo " + strconv.Itoa(sorteo.Loteria.MaxNumeros) + " numeros"})
		return
	}

	monto := sorteo.Loteria.CostoNumero * int64(len(numeros))

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}
	if !GuardJugada(c, h.cfg, user) {
		return
	}
	if user.Saldo < monto {
		c.JSON(http.StatusBadRequest, gin.H{"error": "saldo insuficiente", "monto": monto, "saldo": user.Saldo})
		return
	}
	// Limites voluntarios de gasto del jugador (juego responsable).
	if excede, disponible, motivo := EvaluarGasto(h.db, userID, monto); excede {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":      "tu limite " + motivo + " de gasto se excederia con esta apuesta",
			"disponible": disponible, "motivo": motivo,
		})
		return
	}

	var idApuesta uint
	err := h.db.Transaction(func(tx *gorm.DB) error {
		apuesta := models.Apuesta{
			UserID:       userID,
			SorteoID:     sorteo.ID,
			BoletoTapado: req.BoletoTapado,
			Numeros:      numeros,
			Monto:        monto,
			Estado:       models.ApuestaPendiente,
		}
		if err := tx.Create(&apuesta).Error; err != nil {
			return err
		}
		idApuesta = apuesta.ID
		if err := tx.Model(&models.User{}).Where("id = ?", userID).
			Update("saldo", gorm.Expr("saldo - ?", monto)).Error; err != nil {
			return err
		}
		mov := models.Movimiento{
			UserID:      userID,
			Tipo:        models.MovApuesta,
			Monto:       -monto,
			Descripcion: "Apuesta " + sorteo.Titulo,
		}
		return tx.Create(&mov).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo registrar la apuesta"})
		return
	}

	RegistrarAccionJugador(h.db, c, userID, "apuesta_crear", "apuesta",
		strconv.FormatUint(uint64(idApuesta), 10),
		"sorteo="+strconv.FormatUint(uint64(sorteo.ID), 10)+" monto="+strconv.FormatInt(monto, 10)+
			" numeros="+joinInts(numeros)+" tapado="+strconv.FormatBool(req.BoletoTapado))

	var actualizado models.User
	_ = h.db.First(&actualizado, userID)

	c.JSON(http.StatusCreated, gin.H{
		"id":     idApuesta,
		"monto":  monto,
		"saldo":  actualizado.Saldo,
	})
}

func (h *ApuestasHandler) Mias(c *gin.Context) {
	userID := c.GetUint("userID")
	pagina, porPagina := leerPaginacion(c)

	var total int64
	if err := h.db.Model(&models.Apuesta{}).
		Where("user_id = ?", userID).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron cargar las apuestas"})
		return
	}

	var apuestas []models.Apuesta
	err := h.db.Preload("Sorteo.Loteria").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Limit(porPagina).
		Offset((pagina - 1) * porPagina).
		Find(&apuestas).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron cargar las apuestas"})
		return
	}
	// El número de un boleto tapado solo se expone cuando el sorteo ya se
	// calificó; antes, la API devuelve una lista vacía aunque la fila exista.
	for i := range apuestas {
		if apuestas[i].BoletoTapado && apuestas[i].Sorteo.Estado != models.SorteoPagado {
			apuestas[i].Numeros = []int{}
		}
	}
	respuestaPagina(c, apuestas, total, pagina, porPagina)
}

// numeroAleatorio devuelve un entero uniforme en [0, max). Para los boletos
// tapados el número lo elige el sistema, nunca el jugador.
func numeroAleatorio(max int) int {
	if max <= 1 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(n.Int64())
}

func uniqCount(nums []int) int {
	seen := map[int]bool{}
	for _, n := range nums {
		seen[n] = true
	}
	return len(seen)
}

// Ticket genera un comprobante térmico de una apuesta. Sólo el dueño puede verlo:
// el tique muestra números, monto y premio de esa cuenta.
func (h *ApuestasHandler) Ticket(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de apuesta inválido"})
		return
	}
	var apuesta models.Apuesta
	if err := h.db.Preload("Sorteo.Loteria").First(&apuesta, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "apuesta no encontrada"})
		return
	}
	if apuesta.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "esta apuesta no es tuya"})
		return
	}
	if apuesta.BoletoTapado && apuesta.Sorteo.Estado != models.SorteoPagado {
		c.JSON(http.StatusConflict, gin.H{"error": "el comprobante de un boleto tapado se libera cuando el sorteo se califique"})
		return
	}
	ancho := impresion.NormalizarAncho(0)
	if v := c.Query("ancho"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			ancho = impresion.NormalizarAncho(n)
		}
	}
	jugada := "Sorteo"
	if apuesta.Sorteo.Loteria.Nombre != "" {
		jugada = apuesta.Sorteo.Loteria.Nombre
	}
	if apuesta.Sorteo.Loteria.Tipo != "" {
		jugada += " · " + apuesta.Sorteo.Loteria.Tipo
	}
	d := impresion.Datos{
		Numero:   fmt.Sprintf("%06d", apuesta.ID),
		Fecha:    impresion.FechaLocal(apuesta.CreatedAt),
		Sorteo:   apuesta.Sorteo.Titulo,
		Loteria:  apuesta.Sorteo.Loteria.Codigo,
		Jugada:   jugada,
		Numeros:  impresion.FormatearNumeros(apuesta.Numeros, apuesta.Sorteo.Loteria.LongitudNum),
		Monto:    montoCR(apuesta.Monto),
		Estado:   apuesta.Estado,
		Aciertos: apuesta.Aciertos,
		AnchoPX:  impresion.AnchoPXCalculado(ancho),
	}
	if apuesta.Premio > 0 {
		d.Premio = montoCR(apuesta.Premio)
	}
	html, err := impresion.Generar(d)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo generar el comprobante"})
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// montoCR agrupa miles para que el tique se lea igual que el resto de la app.
func montoCR(v int64) string {
	s := strconv.FormatInt(v, 10)
	if len(s) <= 3 {
		return "₡" + s
	}
	var out strings.Builder
	out.WriteString("₡")
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteRune(ch)
	}
	return out.String()
}
