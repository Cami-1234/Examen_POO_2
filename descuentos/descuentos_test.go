package descuentos

import "testing"

func TestCalcularTotales(t *testing.T) {
	casos := []struct {
		nombre string
		d      EvaluadorDescuento
		final  float64
	}{
		{"tarifa normal", TarifaNormal{}, 230.00},
		{"cupón UIDE10", ParaCupon("uide10"), 207.00},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := CalcularTotales(100, 2, c.d) // subtotal 200, IVA 30, total 230
			if got.Subtotal != 200 || got.IVA != 30 || got.Total != 230 || got.TotalFinal != c.final {
				t.Fatalf("resultado inesperado: %+v", got)
			}
		})
	}
}
