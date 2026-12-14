// Package inventario gestiona los productos y el stock de ShopEZ.
package inventario

import "errors"

// Errores centinela: los handlers HTTP los traducen a códigos de estado.
var (
	ErrNoEncontrado      = errors.New("producto no encontrado")
	ErrStockInsuficiente = errors.New("existencias insuficientes")
	ErrDatosInvalidos    = errors.New("datos de producto inválidos")
	ErrIDDuplicado       = errors.New("ya existe un producto con ese ID")
)

// ProductoBase contiene los atributos comunes. Los campos son privados
// (encapsulación): solo se modifican mediante métodos del paquete.
type ProductoBase struct {
	id     int
	nombre string
	precio float64
	stock  int
}

// ProductoElectronico "hereda" por composición los atributos de ProductoBase.
type ProductoElectronico struct {
	ProductoBase
	GarantiaMeses int
}

// NuevoElectronico valida los datos antes de construir el producto.
func NuevoElectronico(id int, nombre string, precio float64, stock, garantia int) (ProductoElectronico, error) {
	if id <= 0 || nombre == "" || precio <= 0 || stock < 0 || garantia < 0 {
		return ProductoElectronico{}, ErrDatosInvalidos
	}
	return ProductoElectronico{
		ProductoBase:  ProductoBase{id: id, nombre: nombre, precio: precio, stock: stock},
		GarantiaMeses: garantia,
	}, nil
}

// Getters públicos.
func (p ProductoBase) ID() int         { return p.id }
func (p ProductoBase) Nombre() string  { return p.nombre }
func (p ProductoBase) Precio() float64 { return p.precio }
func (p ProductoBase) Stock() int      { return p.stock }

// ProductoDTO es la representación serializable a JSON. encoding/json ignora
// los campos privados, por eso se necesita este tipo con campos exportados.
type ProductoDTO struct {
	ID       int     `json:"id"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Stock    int     `json:"stock"`
	Garantia int     `json:"garantia_meses"`
}

// DTO convierte el producto a su forma serializable.
func (p ProductoElectronico) DTO() ProductoDTO {
	return ProductoDTO{p.id, p.nombre, p.precio, p.stock, p.GarantiaMeses}
}
