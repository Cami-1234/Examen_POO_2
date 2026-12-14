# ShopEZ - Backend E-Commerce

**Versión 3.0** · Proyecto integrador UIDE · Diciembre 2026

| | |
|---|---|
| **Integrante** | Camila Pillajo (trabajo individual) |
| **Fecha** | 13 de diciembre de 2026 |
| **Lenguaje** | Go 1.22 o superior (solo librería estándar, sin dependencias externas) |
| **Repositorio** | https://github.com/Cami-1234/Autonomo_2_POO |

## Objetivo

ShopEZ es un backend modular de comercio electrónico. Expone mediante una API REST la gestión de productos, clientes y pedidos, con respuestas serializadas en JSON, descuentos configurables mediante interfaces y un historial de auditoría de las operaciones.

## Ejecución

```
go run main.go          # servidor en http://localhost:8080
go test -race ./...     # pruebas (incluye prueba de concurrencia)
```

## Servicios web

Los servicios de administración exigen el header `X-Rol: Admin` (simulación de roles, no es autenticación real).

| # | Método y ruta | Función | Rol | Respuestas |
|---|---|---|---|---|
| 1 | `POST /productos` | Registrar producto | Admin | 201, 400, 409 |
| 2 | `GET /productos` (`?max_precio=100`) | Consultar productos, con filtro opcional | Público | 200, 400 |
| 3 | `GET /productos/{id}` | Buscar producto por ID | Público | 200, 400, 404 |
| 4 | `PUT /productos/{id}` | Actualizar producto | Admin | 200, 400, 404 |
| 5 | `DELETE /productos/{id}` | Eliminar producto | Admin | 204, 404 |
| 6 | `POST /clientes` | Registrar cliente | Público | 201, 400 |
| 7 | `GET /clientes` | Consultar clientes | Público | 200 |
| 8 | `POST /pedidos` | Registrar compra (descuenta stock, IVA 15 %, cupón `UIDE10` = 10 %) | Público | 201, 400, 404, 409 |
| 9 | `GET /logs` | Historial de auditoría | Admin | 200 |

### Ejemplos (JSON)

`GET /productos/1`
```json
{"id":1,"nombre":"Laptop Asus ROG","precio":1250,"stock":4,"garantia_meses":12}
```

`POST /pedidos` con `{"cliente_id":1,"producto_id":2,"cantidad":2,"cupon":"UIDE10"}`
```json
{"id":1,"cliente_id":1,"producto_id":2,"cantidad":2,"cupon":"UIDE10",
 "totales":{"subtotal":71,"iva":10.65,"total":81.65,"total_final":73.49}}
```

`POST /pedidos` con stock insuficiente, código 409
```json
{"error":"existencias insuficientes de Laptop Asus ROG"}
```

## Estructura y conocimientos aplicados

| Paquete | Contenido | Unidad |
|---|---|---|
| `funcional` | `Filtrar` y `Mapear` genéricas (funciones puras de orden superior) | 1 |
| `descuentos` | Interfaz `EvaluadorDescuento`, `CalcularTotales` (función pura) | 1 y 3 |
| `inventario` | `ProductoBase` y `ProductoElectronico` (composición), campos privados, getters, DTO | 2 y 3 |
| `usuarios` | Tipo `Rol` con constantes, `Usuario` encapsulado, repositorio | 2 y 3 |
| `api` | Handlers REST, middleware `soloAdmin` (closure), traducción de errores a códigos HTTP | 4 |

- **Encapsulación:** campos privados y acceso por métodos. `encoding/json` ignora campos privados, por eso cada entidad tiene un DTO con etiquetas `json`.
- **Manejo de errores:** errores centinela (`ErrNoEncontrado`, `ErrStockInsuficiente`, ...) comprobados con `errors.Is` y convertidos a 400, 404 o 409.
- **Concurrencia:** los repositorios usan `sync.RWMutex`. La prueba `TestComprasConcurrentes` lanza 20 compras simultáneas sobre un stock de 4 y verifica que se vendan exactamente 4.

## Limitaciones conocidas

- Los datos viven en memoria: se pierden al reiniciar el servidor.
- El rol se toma de un header: cualquiera puede enviarlo. No hay contraseñas ni tokens.
- Solo existe un tipo de producto (electrónico).
- No hay paginación en los listados.
- Los pedidos no se pueden consultar ni cancelar después de creados.
