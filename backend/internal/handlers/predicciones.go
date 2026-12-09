package handlers

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"loteria-backend/internal/models"
)

type PatronPrediccion struct {
	Etiqueta string `json:"etiqueta"`
	Valor    string `json:"valor"`
}

type PrediccionResponse struct {
	SorteoID    uint                 `json:"sorteo_id"`
	Numeros     []int               `json:"numeros"`
	Patrones    []PatronPrediccion  `json:"patrones"`
	GeneradoEn time.Time            `json:"generado_en"`
	Mensaje     string              `json:"mensaje"`
}

// PedirPrediccion devuelve una jugada "espiritual" construida sobre el
// historial real de la lotería: números más frecuentes y patrones recientes.
// No es una garantía de resultado; es un juego de entretenimiento.
func (h *JuegosHandler) PedirPrediccion(c *gin.Context) {
	var req struct {
		SorteoID uint `json:"sorteo_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.SorteoID == 0 {
		c.JSON(400, gin.H{"error": "indica un sorteo valido"})
		return
	}

	userID := c.GetUint("userID")
	var sorteo models.Sorteo
	if err := h.db.Preload("Loteria").First(&sorteo, req.SorteoID).Error; err != nil {
		c.JSON(404, gin.H{"error": "sorteo no encontrado"})
		return
	}
	if sorteo.Estado != models.SorteoAbierto {
		c.JSON(400, gin.H{"error": "este sorteo ya no esta abierto"})
		return
	}
	if !ExigirAcceso(c, h.db, userID, models.ContenidoLoteria, sorteo.Loteria.Codigo) {
		return
	}

	var pasados []models.Sorteo
	if err := h.db.Where("loteria_id = ? AND estado = ?", sorteo.LoteriaID, models.SorteoPagado).
		Order("id desc").Limit(50).Find(&pasados).Error; err != nil {
		c.JSON(500, gin.H{"error": "no se pudo consultar el historial"})
		return
	}

	longitud := sorteo.Loteria.LongitudNum
	if longitud < 1 {
		longitud = 1
	}
	max := int64(1)
	for i := 0; i < longitud; i++ {
		max *= 10
	}
	limit := sorteo.Loteria.MaxNumeros
	if limit < 1 {
		limit = 1
	}
	if limit > int(max) {
		limit = int(max)
	}

	scores := make([]float64, max)
	for i, s := range pasados {
		// Los sorteos más recientes pesan algo más, pero nada como un caso
		// aislado: la estadística sigue siendo la base de la predicción.
		peso := 1.0 / (1.0 + float64(i)*0.65)
		for _, n := range s.NumerosGanadores {
			if n < 0 || int64(n) >= max {
				continue
			}
			scores[n] += peso
		}
	}
	if len(pasados) > 0 {
		// Un respiro de la última jugada: no elimine la memoria del pasado,
		// solo la hace sentir presente en la consulta.
		for _, n := range pasados[0].NumerosGanadores {
			if n >= 0 && int64(n) < max {
				scores[n] += 0.18
			}
		}
	}
	// Pequeña cantidad de ruido para que dos consultas no sean siempre
	// idénticas cuando la historia no distingue entre números.
	for i := range scores {
		scores[i] += rand.Float64() * 0.08
	}

	ordenes := make([]int, max)
	for i := range ordenes {
		ordenes[i] = i
	}
	sort.SliceStable(ordenes, func(a, b int) bool {
		if scores[ordenes[a]] == scores[ordenes[b]] {
			return ordenes[a] < ordenes[b]
		}
		return scores[ordenes[a]] > scores[ordenes[b]]
	})
	numeros := make([]int, 0, limit)
	for i := 0; i < int(max) && i < limit; i++ {
		numeros = append(numeros, ordenes[i])
	}

	// Patrones para que la lectura del genio se sienta concreta, no maga.
	patrones := make([]PatronPrediccion, 0, 3)
	patrones = append(patrones, PatronPrediccion{
		Etiqueta: "Historial consultado",
		Valor:    fmt.Sprintf("%d sorteos calificados de %s", len(pasados), sorteo.Loteria.Nombre),
	})
	if len(pasados) > 0 {
		ultima := pasados[0]
		patrones = append(patrones, PatronPrediccion{
			Etiqueta: "Última jugada",
			Valor:    formatearNumeros(ultima.NumerosGanadores, longitud),
		})
	}
	if len(pasados) > 0 {
		calientes := pasados[0].NumerosGanadores
		if len(calientes) > 0 {
			patrones = append(patrones, PatronPrediccion{
				Etiqueta: "Pulso del más allá",
				Valor:    "La última jugada dejó un eco; la consulta lo armoniza con la frecuencia de la semana.",
			})
		}
	}
	if len(patrones) < 3 {
		patrones = append(patrones, PatronPrediccion{
			Etiqueta: "Sin historial",
			Valor:    "Primera consulta: el genio deja el espacio en blanco y mide el próximo movimiento.",
		})
	}

	c.JSON(200, PrediccionResponse{
		SorteoID:    sorteo.ID,
		Numeros:     numeros,
		Patrones:    patrones,
		GeneradoEn:  time.Now().UTC(),
		Mensaje:     "La voz del más allá leyó el pulso de los sorteos. Esta es una lectura estadística, no una promesa.",
	})
}

func formatearNumeros(numeros []int, longitud int) string {
	out := make([]string, len(numeros))
	for i, n := range numeros {
		s := fmt.Sprintf("%0*d", longitud, n)
		out[i] = s
	}
	return strings.Join(out, " · ")
}