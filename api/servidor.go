// Package api expone ShopEZ como servicios web REST con respuestas JSON.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"Shopez/descuentos"
	"Shopez/funcional"
	"Shopez/inventario"
	"Shopez/usuarios"
)

var errPeticion = errors.New("petición inválida")

// Pedido es a la vez el cuerpo de entrada y la respuesta de POST /pedidos.
// ID y Totales los calcula el servidor; se ignoran si el cliente los envía.
type Pedido struct {
	ID         int                `json:"id"`
	ClienteID  int                `json:"cliente_id"`
	ProductoID int                `json:"producto_id"`
	Cantidad   int                `json:"cantidad"`
	Cupon      string             `json:"cupon,omitempty"`
	Totales    descuentos.Totales `json:"totales"`
}

type peticionProducto struct {
	ID       int     `json:"id"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Stock    int     `json:"stock"`
	Garantia int     `json:"garantia_meses"`
}

// Servidor agrupa las dependencias de los handlers.
type Servidor struct {
	productos *inventario.Repositorio
	clientes  *usuarios.Repositorio
	mu        sync.Mutex
	pedidos   []Pedido
}

func NuevoServidor() *Servidor {
	return &Servidor{productos: inventario.NuevoRepositorio(), clientes: usuarios.NuevoRepositorio()}
}

// Rutas registra los 9 servicios web.
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /productos", soloAdmin(s.crearProducto))
	mux.HandleFunc("GET /productos", s.listarProductos)
	mux.HandleFunc("GET /productos/{id}", s.obtenerProducto)
	mux.HandleFunc("PUT /productos/{id}", soloAdmin(s.actualizarProducto))
	mux.HandleFunc("DELETE /productos/{id}", soloAdmin(s.eliminarProducto))
	mux.HandleFunc("POST /clientes", s.crearCliente)
	mux.HandleFunc("GET /clientes", s.listarClientes)
	mux.HandleFunc("POST /pedidos", s.crearPedido)
	mux.HandleFunc("GET /logs", soloAdmin(s.verLogs))
	return mux
}

// soloAdmin es un middleware (closure): envuelve un handler y exige el header
// X-Rol: Admin. Es una simulación de roles, no autenticación real.
func soloAdmin(siguiente http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Rol") != string(usuarios.RolAdmin) {
			escribirJSON(w, http.StatusForbidden, map[string]string{"error": "se requiere el header X-Rol: Admin"})
			return
		}
		siguiente(w, r)
	}
}

func escribirJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // evita que ">" salga como \u003e en los logs
	enc.Encode(v)
}

// escribirError traduce los errores del dominio a códigos HTTP.
func escribirError(w http.ResponseWriter, err error) {
	estado := http.StatusInternalServerError
	switch {
	case errors.Is(err, inventario.ErrNoEncontrado), errors.Is(err, usuarios.ErrNoEncontrado):
		estado = http.StatusNotFound
	case errors.Is(err, inventario.ErrStockInsuficiente), errors.Is(err, inventario.ErrIDDuplicado):
		estado = http.StatusConflict
	case errors.Is(err, inventario.ErrDatosInvalidos), errors.Is(err, usuarios.ErrDatosInvalidos), errors.Is(err, errPeticion):
		estado = http.StatusBadRequest
	}
	escribirJSON(w, estado, map[string]string{"error": err.Error()})
}

func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: JSON mal formado (%v)", errPeticion, err)
	}
	return nil
}

func idDeRuta(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, fmt.Errorf("%w: el id debe ser numérico", errPeticion)
	}
	return id, nil
}

// 1. POST /productos
func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	var in peticionProducto
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	p, err := inventario.NuevoElectronico(in.ID, in.Nombre, in.Precio, in.Stock, in.Garantia)
	if err == nil {
		err = s.productos.Agregar(p)
	}
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, p.DTO())
}

// 2. GET /productos  (filtro opcional: ?max_precio=100)
func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	lista := s.productos.Listar()
	if v := r.URL.Query().Get("max_precio"); v != "" {
		max, err := strconv.ParseFloat(v, 64)
		if err != nil {
			escribirError(w, fmt.Errorf("%w: max_precio debe ser numérico", errPeticion))
			return
		}
		lista = funcional.Filtrar(lista, func(p inventario.ProductoElectronico) bool { return p.Precio() <= max })
	}
	escribirJSON(w, http.StatusOK, funcional.Mapear(lista, inventario.ProductoElectronico.DTO))
}

// 3. GET /productos/{id}
func (s *Servidor) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.productos.Obtener(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, p.DTO())
}

// 4. PUT /productos/{id}
func (s *Servidor) actualizarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, err)
		return
	}
	var in peticionProducto
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	p, err := inventario.NuevoElectronico(id, in.Nombre, in.Precio, in.Stock, in.Garantia)
	if err == nil {
		err = s.productos.Actualizar(p)
	}
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, p.DTO())
}

// 5. DELETE /productos/{id}
func (s *Servidor) eliminarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err == nil {
		err = s.productos.Eliminar(id)
	}
	if err != nil {
		escribirError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// 6. POST /clientes
func (s *Servidor) crearCliente(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nombre string `json:"nombre"`
	}
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	u, err := s.clientes.Registrar(in.Nombre, usuarios.RolCliente)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, u.DTO())
}

// 7. GET /clientes
func (s *Servidor) listarClientes(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, funcional.Mapear(s.clientes.Listar(), usuarios.Usuario.DTO))
}

// 8. POST /pedidos
func (s *Servidor) crearPedido(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	if err := leerJSON(w, r, &p); err != nil {
		escribirError(w, err)
		return
	}
	if _, err := s.clientes.Obtener(p.ClienteID); err != nil {
		escribirError(w, err)
		return
	}
	prod, err := s.productos.ReducirStock(p.ProductoID, p.Cantidad)
	if err != nil {
		escribirError(w, err)
		return
	}
	p.Totales = descuentos.CalcularTotales(prod.Precio(), p.Cantidad, descuentos.ParaCupon(p.Cupon))
	s.mu.Lock()
	p.ID = len(s.pedidos) + 1
	s.pedidos = append(s.pedidos, p)
	s.mu.Unlock()
	s.productos.RegistrarLog(fmt.Sprintf("CLIENTE %d: compra -> %d x %s | total final $%.2f",
		p.ClienteID, p.Cantidad, prod.Nombre(), p.Totales.TotalFinal))
	escribirJSON(w, http.StatusCreated, p)
}

// 9. GET /logs
func (s *Servidor) verLogs(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, s.productos.Logs())
}
