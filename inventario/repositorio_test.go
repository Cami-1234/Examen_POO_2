package inventario

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestReducirStockErrores(t *testing.T) {
	r := NuevoRepositorio()
	if _, err := r.ReducirStock(1, 0); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("cantidad 0: se esperaba ErrDatosInvalidos, se obtuvo %v", err)
	}
	if _, err := r.ReducirStock(99, 1); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("id inexistente: se esperaba ErrNoEncontrado, se obtuvo %v", err)
	}
	if _, err := r.ReducirStock(1, 100); !errors.Is(err, ErrStockInsuficiente) {
		t.Errorf("stock: se esperaba ErrStockInsuficiente, se obtuvo %v", err)
	}
}

func TestAgregarDuplicadoYValidacion(t *testing.T) {
	r := NuevoRepositorio()
	p, _ := NuevoElectronico(1, "Otro", 10, 1, 1)
	if err := r.Agregar(p); !errors.Is(err, ErrIDDuplicado) {
		t.Errorf("se esperaba ErrIDDuplicado, se obtuvo %v", err)
	}
	if _, err := NuevoElectronico(5, "", 10, 1, 1); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("nombre vacío: se esperaba ErrDatosInvalidos, se obtuvo %v", err)
	}
}

// Con -race demuestra que 20 compras simultáneas de 1 unidad sobre un stock
// de 4 (Laptop) venden exactamente 4, nunca más.
func TestComprasConcurrentes(t *testing.T) {
	r := NuevoRepositorio()
	var exitos int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.ReducirStock(1, 1); err == nil {
				atomic.AddInt32(&exitos, 1)
			}
		}()
	}
	wg.Wait()
	if exitos != 4 {
		t.Fatalf("se vendieron %d unidades, se esperaban 4", exitos)
	}
}
