// Package usuarios gestiona los perfiles de administrador y cliente.
package usuarios

import (
	"errors"
	"sync"
)

var (
	ErrNoEncontrado   = errors.New("usuario no encontrado")
	ErrDatosInvalidos = errors.New("datos de usuario inválidos")
)

// Rol es un tipo propio: el compilador evita typos como "admin" o "Admn".
type Rol string

const (
	RolAdmin   Rol = "Admin"
	RolCliente Rol = "Cliente"
)

// Usuario tiene campos privados (encapsulación).
type Usuario struct {
	id     int
	nombre string
	rol    Rol
}

// NuevoUsuario valida nombre y rol.
func NuevoUsuario(id int, nombre string, rol Rol) (Usuario, error) {
	if nombre == "" || (rol != RolAdmin && rol != RolCliente) {
		return Usuario{}, ErrDatosInvalidos
	}
	return Usuario{id: id, nombre: nombre, rol: rol}, nil
}

func (u Usuario) ID() int        { return u.id }
func (u Usuario) Nombre() string { return u.nombre }
func (u Usuario) Rol() Rol       { return u.rol }

// UsuarioDTO es la forma serializable a JSON.
type UsuarioDTO struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
}

func (u Usuario) DTO() UsuarioDTO { return UsuarioDTO{u.id, u.nombre, string(u.rol)} }

// Repositorio guarda los usuarios en memoria, protegido por mutex.
type Repositorio struct {
	mu    sync.RWMutex
	lista []Usuario
}

// NuevoRepositorio crea el repositorio con un cliente de ejemplo.
func NuevoRepositorio() *Repositorio {
	r := &Repositorio{}
	u, _ := NuevoUsuario(1, "Consumidor Final", RolCliente) // dato fijo y válido
	r.lista = append(r.lista, u)
	return r
}

// Registrar crea un usuario con ID autoincremental.
func (r *Repositorio) Registrar(nombre string, rol Rol) (Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, err := NuevoUsuario(len(r.lista)+1, nombre, rol)
	if err != nil {
		return Usuario{}, err
	}
	r.lista = append(r.lista, u)
	return u, nil
}

// Listar devuelve una copia de los usuarios.
func (r *Repositorio) Listar() []Usuario {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copia := make([]Usuario, len(r.lista))
	copy(copia, r.lista)
	return copia
}

// Obtener busca un usuario por ID.
func (r *Repositorio) Obtener(id int) (Usuario, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.lista {
		if u.id == id {
			return u, nil
		}
	}
	return Usuario{}, ErrNoEncontrado
}
