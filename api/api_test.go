package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ecommercego/tienda"
)

// servidor crea una API sobre una tienda con datos de ejemplo.
// httptest permite probar los handlers sin abrir un puerto real.
func servidor(t *testing.T) http.Handler {
	t.Helper()
	ti, err := tienda.NewConDatosDemo()
	if err != nil {
		t.Fatal(err)
	}
	return New(ti).Rutas()
}

// pedir hace una solicitud y devuelve el código y el cuerpo decodificado.
func pedir(t *testing.T, h http.Handler, metodo, ruta, cuerpo string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var datos map[string]any
	if rec.Body.Len() > 0 && strings.HasPrefix(strings.TrimSpace(rec.Body.String()), "{") {
		if err := json.Unmarshal(rec.Body.Bytes(), &datos); err != nil {
			t.Fatalf("%s %s: la respuesta no es JSON: %v", metodo, ruta, err)
		}
	}
	return rec.Code, datos
}

// pedirLista es como pedir, pero para respuestas que son un arreglo JSON.
func pedirLista(t *testing.T, h http.Handler, ruta string) []map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", ruta, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: código %d", ruta, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("GET %s: Content-Type %q", ruta, ct)
	}
	var lista []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("GET %s: no es un arreglo JSON: %v", ruta, err)
	}
	return lista
}

// PRUEBAS DE SERVICIOS: cada servicio con su código HTTP esperado, en casos
// buenos y malos. Se ejecutan en orden sobre la misma tienda.
func TestServicios(t *testing.T) {
	h := servidor(t)
	casos := []struct {
		metodo, ruta, cuerpo string
		codigo               int
	}{
		{"GET", "/", "", 200},
		{"GET", "/productos/1", "", 200},
		{"GET", "/productos/99", "", 404},
		{"GET", "/productos/abc", "", 400},
		{"POST", "/productos", `{"nombre":"Webcam HD","precio":30,"stock":4}`, 201},
		{"POST", "/productos", `{"nombre":"","precio":30,"stock":4}`, 400},
		{"POST", "/productos", `{"nombre":"X","precio":-1,"stock":4}`, 400},
		{"POST", "/productos", `{"nombre":"X","precioo":5}`, 400}, // campo mal escrito
		{"POST", "/productos", `{esto no es json`, 400},
		{"PUT", "/productos/5", `{"precio":27.5}`, 200},
		{"PUT", "/productos/5", `{"precio":0}`, 400},
		{"PUT", "/productos/99", `{"precio":10}`, 404},
		{"DELETE", "/productos/5", "", 204},
		{"DELETE", "/productos/5", "", 404},
		{"POST", "/clientes", `{"nombre":"Luis Paz","correo":"luis@correo.com"}`, 201},
		{"POST", "/clientes", `{"nombre":"Otro","correo":"LUIS@correo.com"}`, 409},
		{"POST", "/clientes", `{"nombre":"Malo","correo":"sin-arroba"}`, 400},
		{"GET", "/clientes/2", "", 200},
		{"GET", "/clientes/50", "", 404},
		{"GET", "/carritos/2", "", 200},
		{"GET", "/carritos/50", "", 404},
		{"POST", "/carritos/2/items", `{"productoId":1,"cantidad":2}`, 200},
		{"POST", "/carritos/2/items", `{"productoId":3,"cantidad":99}`, 409},
		{"POST", "/carritos/2/items", `{"productoId":1,"cantidad":0}`, 400},
		{"POST", "/carritos/2/items", `{"productoId":77,"cantidad":1}`, 404},
		{"DELETE", "/carritos/2/items/3", "", 404},
		{"GET", "/envios?subtotal=40", "", 200},
		{"GET", "/envios?subtotal=-5", "", 400},
		{"POST", "/pedidos", `{"clienteId":2,"envio":"dron"}`, 400},
		{"POST", "/pedidos", `{"clienteId":2,"envio":"express"}`, 201},
		{"POST", "/pedidos", `{"clienteId":2,"envio":"express"}`, 409}, // carrito ya vacío
		{"GET", "/pedidos/1", "", 200},
		{"GET", "/pedidos/9", "", 404},
		{"GET", "/pedidos?estado=raro", "", 400},
		{"PUT", "/pedidos/1/cancelar", "", 200},
		{"PUT", "/pedidos/1/cancelar", "", 409},
		{"GET", "/resumen", "", 200},
		{"PATCH", "/productos/1", "", 405}, // método no permitido (lo responde el mux)
	}
	for _, c := range casos {
		codigo, datos := pedir(t, h, c.metodo, c.ruta, c.cuerpo)
		if codigo != c.codigo {
			t.Errorf("%s %s: esperado %d, llegó %d %v", c.metodo, c.ruta, c.codigo, codigo, datos)
		}
		// Todo error del sistema llega como {"error": "..."}.
		if codigo >= 400 && codigo != 405 && datos["error"] == nil {
			t.Errorf("%s %s: el error no trae el campo \"error\"", c.metodo, c.ruta)
		}
	}
}

// Las listas responden [] (y no null) aunque estén vacías.
func TestListasVaciasSonArreglos(t *testing.T) {
	h := servidor(t)
	if lista := pedirLista(t, h, "/pedidos"); len(lista) != 0 {
		t.Errorf("esperaba [], llegó %v", lista)
	}
	if lista := pedirLista(t, h, "/productos"); len(lista) != 4 {
		t.Errorf("esperaba 4 productos de ejemplo, llegaron %d", len(lista))
	}
	if lista := pedirLista(t, h, "/envios?subtotal=60"); len(lista) != 3 {
		t.Errorf("esperaba 3 métodos de envío, llegaron %d", len(lista))
	}
}

// ESCENARIO DE ACEPTACIÓN 1 (como lo haría un usuario):
// "Un cliente nuevo se registra, agrega dos productos al carrito, elige envío
// estándar, confirma y luego consulta su pedido: el stock bajó y el total es
// correcto".
func TestAceptacionCompraCompleta(t *testing.T) {
	h := servidor(t)

	_, cli := pedir(t, h, "POST", "/clientes", `{"nombre":"Maria Lopez","correo":"maria@correo.com"}`)
	id := int(cli["id"].(float64)) // los números del JSON llegan como float64

	pedir(t, h, "POST", fmt.Sprintf("/carritos/%d/items", id), `{"productoId":2,"cantidad":2}`) // 2 x 12.50
	_, car := pedir(t, h, "POST", fmt.Sprintf("/carritos/%d/items", id), `{"productoId":1,"cantidad":1}`)
	if car["subtotal"].(float64) != 50 {
		t.Fatalf("subtotal esperado 50, llegó %v", car["subtotal"])
	}

	codigo, ped := pedir(t, h, "POST", "/pedidos", fmt.Sprintf(`{"clienteId":%d,"envio":"estandar"}`, id))
	if codigo != 201 {
		t.Fatalf("confirmar: %d %v", codigo, ped)
	}
	// Subtotal $50: el envío estándar es gratis (regla del AA1).
	if ped["total"].(float64) != 50 || ped["estado"] != "confirmado" {
		t.Errorf("pedido inesperado: %v", ped)
	}

	_, consultado := pedir(t, h, "GET", fmt.Sprintf("/pedidos/%v", ped["id"]), "")
	if consultado["cliente"] != "Maria Lopez" {
		t.Errorf("el pedido consultado no es el de Maria: %v", consultado)
	}
	_, mouse := pedir(t, h, "GET", "/productos/2", "")
	if mouse["stock"].(float64) != 18 {
		t.Errorf("stock del mouse esperado 18, llegó %v", mouse["stock"])
	}
}

// ESCENARIO DE ACEPTACIÓN 2:
// "El administrador sube el precio de un producto después de una venta: el
// pedido antiguo conserva el precio con el que se compró".
func TestAceptacionPrecioHistorico(t *testing.T) {
	h := servidor(t)
	pedir(t, h, "POST", "/carritos/1/items", `{"productoId":3,"cantidad":1}`)
	_, ped := pedir(t, h, "POST", "/pedidos", `{"clienteId":1,"envio":"retiro"}`)
	pedir(t, h, "PUT", "/productos/3", `{"precio":60}`)

	_, despues := pedir(t, h, "GET", fmt.Sprintf("/pedidos/%v", ped["id"]), "")
	if despues["total"].(float64) != 45.90 {
		t.Errorf("el pedido cambió de precio: %v", despues["total"])
	}
}

// ESCENARIO DE ACEPTACIÓN 3:
// "Un cliente compra todo el stock, cancela, y otro cliente puede comprarlo".
func TestAceptacionCancelarLiberaStock(t *testing.T) {
	h := servidor(t)
	pedir(t, h, "POST", "/clientes", `{"nombre":"Pedro","correo":"pedro@correo.com"}`)
	pedir(t, h, "POST", "/carritos/1/items", `{"productoId":4,"cantidad":3}`) // los 3 monitores
	_, ped := pedir(t, h, "POST", "/pedidos", `{"clienteId":1,"envio":"express"}`)

	if codigo, _ := pedir(t, h, "POST", "/carritos/2/items", `{"productoId":4,"cantidad":1}`); codigo != 409 {
		t.Fatalf("sin stock debía responder 409, llegó %d", codigo)
	}
	pedir(t, h, "PUT", fmt.Sprintf("/pedidos/%v/cancelar", ped["id"]), "")
	if codigo, _ := pedir(t, h, "POST", "/carritos/2/items", `{"productoId":4,"cantidad":1}`); codigo != 200 {
		t.Errorf("tras cancelar debía haber stock, llegó %d", codigo)
	}
}

// CONCURRENCIA a través de HTTP: 30 compradores piden al mismo tiempo el
// teclado (stock 5) con un servidor real de prueba (httptest.NewServer), donde
// cada solicitud corre en su propia goroutine, igual que en producción.
func TestServiciosConcurrentes(t *testing.T) {
	srv := httptest.NewServer(servidor(t))
	defer srv.Close()
	const compradores = 30

	// Preparación secuencial: registrar a todos y poner 1 teclado en cada carrito
	// (el carrito no reserva stock). Los IDs van del 2 en adelante: el 1 es Ana.
	post := func(ruta, cuerpo string) int {
		resp, err := http.Post(srv.URL+ruta, "application/json", strings.NewReader(cuerpo))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	for i := 2; i < 2+compradores; i++ {
		if post("/clientes", fmt.Sprintf(`{"nombre":"C%d","correo":"c%d@correo.com"}`, i, i)) != 201 ||
			post(fmt.Sprintf("/carritos/%d/items", i), `{"productoId":3,"cantidad":1}`) != 200 {
			t.Fatalf("preparación del comprador %d falló", i)
		}
	}

	salida := make(chan struct{})
	codigos := make(chan int, compradores)
	var wg sync.WaitGroup
	for id := 2; id < 2+compradores; id++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-salida // todos confirman a la vez
			pedido := strings.NewReader(fmt.Sprintf(`{"clienteId":%d,"envio":"retiro"}`, id))
			resp, err := http.Post(srv.URL+"/pedidos", "application/json", pedido)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			codigos <- resp.StatusCode
		}()
	}
	close(salida)
	wg.Wait()
	close(codigos)

	cuenta := map[int]int{}
	for c := range codigos {
		cuenta[c]++
	}
	if cuenta[201] != 5 || cuenta[409] != compradores-5 {
		t.Errorf("esperado 5 ventas y %d rechazos, llegó %v", compradores-5, cuenta)
	}
	resp, err := http.Get(srv.URL + "/productos/3")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var teclado struct{ Stock int }
	json.NewDecoder(resp.Body).Decode(&teclado)
	if teclado.Stock != 0 {
		t.Errorf("stock final esperado 0, llegó %d", teclado.Stock)
	}
}
