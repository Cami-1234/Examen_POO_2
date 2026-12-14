package inventario

import (
	"fmt"
	"sync"
)

// Repositorio es la "base de datos" en memoria. El mutex protege los datos
// porque cada petición HTTP corre en su propia goroutine.
type Repositorio struct {
	mu        sync.RWMutex
	productos []ProductoElectronico
	logs      []string
}

// NuevoRepositorio crea el repositorio con tres productos de ejemplo.
func NuevoRepositorio() *Repositorio {
	r := &Repositorio{}
	semilla := []struct {
		id     int
		nombre string
		precio float64
		stock  int
		gar    int
	}{
		{1, "Laptop Asus ROG", 1250.00, 4, 12},
		{2, "Mouse Óptico Logitech", 35.50, 15, 6},
		{3, "Teclado Mecánico Corsair", 85.00, 8, 12},
	}
	for _, s := range semilla {
		p, _ := NuevoElectronico(s.id, s.nombre, s.precio, s.stock, s.gar) // datos fijos y válidos
		r.productos = append(r.productos, p)
	}
	return r
}

// indice devuelve la posición del producto o -1. Requiere el lock tomado.
func (r *Repositorio) indice(id int) int {
	for i := range r.productos {
		if r.productos[i].id == id {
			return i
		}
	}
	return -1
}

func (r *Repositorio) registrar(msg string) { r.logs = append(r.logs, msg) }

// RegistrarLog agrega una línea al historial de auditoría.
func (r *Repositorio) RegistrarLog(msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.registrar(msg)
}

// Logs devuelve una copia del historial.
func (r *Repositorio) Logs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copia := make([]string, len(r.logs))
	copy(copia, r.logs)
	return copia
}

// Agregar inserta un producto nuevo.
func (r *Repositorio) Agregar(p ProductoElectronico) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.indice(p.id) != -1 {
		return ErrIDDuplicado
	}
	r.productos = append(r.productos, p)
	r.registrar(fmt.Sprintf("ADMIN: producto agregado -> ID %d | %s | stock inicial %d", p.id, p.nombre, p.stock))
	return nil
}

// Listar devuelve una copia del catálogo.
func (r *Repositorio) Listar() []ProductoElectronico {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copia := make([]ProductoElectronico, len(r.productos))
	copy(copia, r.productos)
	return copia
}

// Obtener busca un producto por ID.
func (r *Repositorio) Obtener(id int) (ProductoElectronico, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i := r.indice(id)
	if i == -1 {
		return ProductoElectronico{}, ErrNoEncontrado
	}
	return r.productos[i], nil
}

// Actualizar reemplaza los datos del producto con el mismo ID.
func (r *Repositorio) Actualizar(p ProductoElectronico) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.indice(p.id)
	if i == -1 {
		return ErrNoEncontrado
	}
	r.productos[i] = p
	r.registrar(fmt.Sprintf("ADMIN: producto actualizado -> ID %d | %s", p.id, p.nombre))
	return nil
}

// Eliminar borra un producto.
func (r *Repositorio) Eliminar(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.indice(id)
	if i == -1 {
		return ErrNoEncontrado
	}
	r.registrar(fmt.Sprintf("ADMIN: producto eliminado -> ID %d | %s", id, r.productos[i].nombre))
	r.productos = append(r.productos[:i], r.productos[i+1:]...)
	return nil
}

// ReducirStock verifica y descuenta existencias de forma atómica: dos compras
// simultáneas no pueden vender el mismo stock dos veces.
func (r *Repositorio) ReducirStock(id, cantidad int) (ProductoElectronico, error) {
	if cantidad <= 0 {
		return ProductoElectronico{}, fmt.Errorf("%w: la cantidad debe ser mayor a cero", ErrDatosInvalidos)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.indice(id)
	if i == -1 {
		return ProductoElectronico{}, ErrNoEncontrado
	}
	if r.productos[i].stock < cantidad {
		return ProductoElectronico{}, fmt.Errorf("%w de %s", ErrStockInsuficiente, r.productos[i].nombre)
	}
	r.productos[i].stock -= cantidad
	return r.productos[i], nil
}
