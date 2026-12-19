package casino

import (
	"testing"
)

// Prueba cruzada del motor gemelo: las trazas y sus resultados los genera el
// motor TypeScript (pinballFisica.ts) con gen_trazas.mjs, y acá el motor Go
// tiene que reproducir el mismo puntaje, numero de bolas y frames. Si este test
// falla, los dos motores divergen y la verificacion del servidor no sirve.
// La fixture canonica es testdata/pinball_trazas.json.gz (200 partidas); el
// JSON plano legacy no se conserva porque el generador no exporta porBola.

func TestMotorGemelo(t *testing.T) {
	casos := leerTrazasTS(t)
	fallan := 0
	for _, c := range casos {
		evs := make([]EventoPinball, len(c.Eventos))
		for i, e := range c.Eventos {
			evs[i] = EventoPinball{F: e.F, K: e.K, V: e.V}
		}
		got := SimularPinball(evs)
		if got.Puntaje != c.PuntajeTS || got.Lanzamientos != c.Bolas || got.Frames != c.Frames {
			fallan++
			t.Errorf("caso %d: TS=%d pts/%d bolas/%d frames, GO=%d pts/%d bolas/%d frames",
				c.N, c.PuntajeTS, c.Bolas, c.Frames, got.Puntaje, got.Lanzamientos, got.Frames)
		}
	}
	t.Logf("casos reproducidos idéntico: %d/%d", len(casos)-fallan, len(casos))
	if fallan > 0 {
		t.Fatalf("%d casos divergieron entre TS y GO", fallan)
	}
}
