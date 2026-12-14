// Package descuentos aplica la lógica de precios mediante una interfaz,
// de modo que añadir una promoción nueva no obliga a tocar el resto del código.
package descuentos

import (
	"math"
	"strings"
)

// TasaIVA vigente usada en ShopEZ.
const TasaIVA = 0.15

// EvaluadorDescuento es la interfaz común de todas las políticas de descuento.
type EvaluadorDescuento interface {
	Procesar(monto float64) float64
}

// DescuentoUIDE aplica 10 % de descuento estudiantil.
type DescuentoUIDE struct{}

func (DescuentoUIDE) Procesar(monto float64) float64 { return monto * 0.90 }

// TarifaNormal no modifica el monto.
type TarifaNormal struct{}

func (TarifaNormal) Procesar(monto float64) float64 { return monto }

// ParaCupon elige la política según el cupón recibido.
func ParaCupon(cupon string) EvaluadorDescuento {
	if strings.EqualFold(strings.TrimSpace(cupon), "UIDE10") {
		return DescuentoUIDE{}
	}
	return TarifaNormal{}
}

// Totales es el desglose de una compra, serializable a JSON.
type Totales struct {
	Subtotal   float64 `json:"subtotal"`
	IVA        float64 `json:"iva"`
	Total      float64 `json:"total"`
	TotalFinal float64 `json:"total_final"`
}

func redondear(x float64) float64 { return math.Round(x*100) / 100 }

// CalcularTotales es una función pura: mismo resultado para los mismos
// argumentos, sin imprimir ni modificar estado externo.
func CalcularTotales(precio float64, cantidad int, d EvaluadorDescuento) Totales {
	subtotal := precio * float64(cantidad)
	iva := subtotal * TasaIVA
	total := subtotal + iva
	return Totales{
		Subtotal:   redondear(subtotal),
		IVA:        redondear(iva),
		Total:      redondear(total),
		TotalFinal: redondear(d.Procesar(total)),
	}
}
