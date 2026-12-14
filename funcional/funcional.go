// Package funcional agrupa funciones puras de orden superior (Unidad 1).
// No tienen estado ni efectos secundarios: reciben datos y devuelven datos nuevos.
package funcional

// Filtrar devuelve un slice nuevo con los elementos que cumplen el predicado.
func Filtrar[E any](xs []E, cumple func(E) bool) []E {
	salida := make([]E, 0, len(xs))
	for _, x := range xs {
		if cumple(x) {
			salida = append(salida, x)
		}
	}
	return salida
}

// Mapear transforma cada elemento con f y devuelve un slice nuevo.
func Mapear[E, T any](xs []E, f func(E) T) []T {
	salida := make([]T, 0, len(xs))
	for _, x := range xs {
		salida = append(salida, f(x))
	}
	return salida
}
