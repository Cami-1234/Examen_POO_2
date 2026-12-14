package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func llamar(h http.Handler, metodo, ruta, cuerpo string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestServiciosWeb(t *testing.T) {
	h := NuevoServidor().Rutas()
	admin := map[string]string{"X-Rol": "Admin"}

	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		headers                      map[string]string
		esperado                     int
	}{
		{"listar productos", "GET", "/productos", "", nil, 200},
		{"filtrar por precio", "GET", "/productos?max_precio=100", "", nil, 200},
		{"precio inválido", "GET", "/productos?max_precio=abc", "", nil, 400},
		{"obtener existente", "GET", "/productos/1", "", nil, 200},
		{"obtener inexistente", "GET", "/productos/99", "", nil, 404},
		{"id no numérico", "GET", "/productos/xx", "", nil, 400},
		{"crear sin rol", "POST", "/productos", `{"id":9,"nombre":"X","precio":1,"stock":1}`, nil, 403},
		{"crear como admin", "POST", "/productos", `{"id":9,"nombre":"Monitor","precio":200,"stock":3,"garantia_meses":12}`, admin, 201},
		{"crear duplicado", "POST", "/productos", `{"id":9,"nombre":"Monitor","precio":200,"stock":3}`, admin, 409},
		{"crear inválido", "POST", "/productos", `{"id":10,"nombre":"","precio":200,"stock":3}`, admin, 400},
		{"JSON mal formado", "POST", "/productos", `{no es json`, admin, 400},
		{"actualizar", "PUT", "/productos/9", `{"nombre":"Monitor 27","precio":220,"stock":2,"garantia_meses":12}`, admin, 200},
		{"eliminar", "DELETE", "/productos/9", "", admin, 204},
		{"eliminar otra vez", "DELETE", "/productos/9", "", admin, 404},
		{"crear cliente", "POST", "/clientes", `{"nombre":"Camila"}`, nil, 201},
		{"listar clientes", "GET", "/clientes", "", nil, 200},
		{"pedido válido", "POST", "/pedidos", `{"cliente_id":1,"producto_id":2,"cantidad":2,"cupon":"UIDE10"}`, nil, 201},
		{"pedido sin stock", "POST", "/pedidos", `{"cliente_id":1,"producto_id":1,"cantidad":50}`, nil, 409},
		{"pedido cliente inexistente", "POST", "/pedidos", `{"cliente_id":77,"producto_id":1,"cantidad":1}`, nil, 404},
		{"logs sin rol", "GET", "/logs", "", nil, 403},
		{"logs admin", "GET", "/logs", "", admin, 200},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := llamar(h, c.metodo, c.ruta, c.cuerpo, c.headers)
			if rec.Code != c.esperado {
				t.Fatalf("%s %s: código %d, se esperaba %d (%s)", c.metodo, c.ruta, rec.Code, c.esperado, rec.Body.String())
			}
		})
	}
}

func TestPedidoTotales(t *testing.T) {
	h := NuevoServidor().Rutas()
	rec := llamar(h, "POST", "/pedidos", `{"cliente_id":1,"producto_id":2,"cantidad":2,"cupon":"UIDE10"}`, nil)
	var p Pedido
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	// 2 x 35.50 = 71.00; IVA 10.65; total 81.65; con 10 % -> 73.49 (redondeo a centavos)
	if p.Totales.Subtotal != 71 || p.Totales.TotalFinal != 73.49 {
		t.Fatalf("totales inesperados: %+v", p.Totales)
	}
}
