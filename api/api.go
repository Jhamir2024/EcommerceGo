// Package api expone la tienda como servicios web que reciben y responden JSON.
//
//	GET    /                                   200  lista de servicios
//	GET    /productos                          200  catálogo
//	POST   /productos                          201  crear producto · 400
//	GET    /productos/{id}                     200  un producto · 404
//	PUT    /productos/{id}                     200  cambiar precio · 400 · 404
//	DELETE /productos/{id}                     204  eliminar · 404
//	GET    /clientes                           200  clientes
//	POST   /clientes                           201  registrar · 400 · 409
//	GET    /clientes/{id}                      200  un cliente · 404
//	GET    /carritos/{cliente}                 200  ver carrito · 404
//	POST   /carritos/{cliente}/items           200  agregar producto · 400 · 404 · 409
//	DELETE /carritos/{cliente}/items/{producto} 200 quitar producto · 404
//	GET    /envios?subtotal=40                 200  métodos de envío y su costo
//	POST   /pedidos                            201  confirmar compra · 400 · 404 · 409
//	GET    /pedidos?estado=confirmado          200  historial (filtro opcional)
//	GET    /pedidos/{id}                       200  un pedido · 404
//	PUT    /pedidos/{id}/cancelar              200  cancelar y devolver stock · 404 · 409
//	GET    /resumen                            200  ventas
//
// Los handlers SOLO traducen: leen el JSON, llaman a un método de
// tienda.Tienda (que tiene el Mutex) y responden. No guardan datos propios.
// net/http atiende cada solicitud en su propia goroutine.
package api

import (
	"fmt"
	"net/http"
	"strconv"

	"ecommercego/tienda"
)

// API conecta las rutas HTTP con la tienda.
type API struct {
	tienda *tienda.Tienda
}

// New crea la API sobre una tienda ya creada.
func New(t *tienda.Tienda) *API { return &API{tienda: t} }

// Rutas registra los servicios. Desde Go 1.22 el patrón puede llevar el
// método ("GET /productos") y comodines ("{id}"), que se leen con PathValue.
func (a *API) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.indice) // {$} = solo "/" exacto, no cualquier ruta

	mux.HandleFunc("GET /productos", a.listarProductos)
	mux.HandleFunc("POST /productos", a.crearProducto)
	mux.HandleFunc("GET /productos/{id}", a.verProducto)
	mux.HandleFunc("PUT /productos/{id}", a.cambiarPrecio)
	mux.HandleFunc("DELETE /productos/{id}", a.eliminarProducto)

	mux.HandleFunc("GET /clientes", a.listarClientes)
	mux.HandleFunc("POST /clientes", a.registrarCliente)
	mux.HandleFunc("GET /clientes/{id}", a.verCliente)

	mux.HandleFunc("GET /carritos/{cliente}", a.verCarrito)
	mux.HandleFunc("POST /carritos/{cliente}/items", a.agregarAlCarrito)
	mux.HandleFunc("DELETE /carritos/{cliente}/items/{producto}", a.quitarDelCarrito)

	mux.HandleFunc("GET /envios", a.listarEnvios)

	mux.HandleFunc("POST /pedidos", a.confirmarPedido)
	mux.HandleFunc("GET /pedidos", a.listarPedidos)
	mux.HandleFunc("GET /pedidos/{id}", a.verPedido)
	mux.HandleFunc("PUT /pedidos/{id}/cancelar", a.cancelarPedido)

	mux.HandleFunc("GET /resumen", a.resumen)
	return registrar(mux)
}

// numero lee un comodín de la ruta ({id}, {cliente}...) como entero positivo.
func numero(r *http.Request, nombre string) (int, error) {
	texto := r.PathValue(nombre)
	n, err := strconv.Atoi(texto)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%w: %s %q debe ser un numero entero mayor que 0", errDatos, nombre, texto)
	}
	return n, nil
}

// ---------------- ÍNDICE ----------------

func (a *API) indice(w http.ResponseWriter, r *http.Request) {
	responder(w, http.StatusOK, map[string]any{
		"sistema": "Tienda Go · Sistema de Gestion de E-commerce",
		"servicios": []string{
			"GET /productos", "POST /productos", "GET /productos/{id}", "PUT /productos/{id}",
			"DELETE /productos/{id}", "GET /clientes", "POST /clientes", "GET /clientes/{id}",
			"GET /carritos/{cliente}", "POST /carritos/{cliente}/items",
			"DELETE /carritos/{cliente}/items/{producto}", "GET /envios?subtotal=40",
			"POST /pedidos", "GET /pedidos?estado=confirmado", "GET /pedidos/{id}",
			"PUT /pedidos/{id}/cancelar", "GET /resumen",
		},
	})
}

// ---------------- PRODUCTOS ----------------

func (a *API) listarProductos(w http.ResponseWriter, r *http.Request) {
	responder(w, http.StatusOK, a.tienda.Productos())
}

func (a *API) crearProducto(w http.ResponseWriter, r *http.Request) {
	var datos nuevoProducto
	if err := leer(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.AgregarProducto(datos.Nombre, datos.Precio, datos.Stock)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, p)
}

func (a *API) verProducto(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.Producto(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, p)
}

func (a *API) cambiarPrecio(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	var datos cambioPrecio
	if err := leer(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.CambiarPrecio(id, datos.Precio)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, p)
}

func (a *API) eliminarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	if err := a.tienda.EliminarProducto(id); err != nil {
		responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: hecho, sin cuerpo
}

// ---------------- CLIENTES ----------------

func (a *API) listarClientes(w http.ResponseWriter, r *http.Request) {
	responder(w, http.StatusOK, a.tienda.Clientes())
}

func (a *API) registrarCliente(w http.ResponseWriter, r *http.Request) {
	var datos nuevoCliente
	if err := leer(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	c, err := a.tienda.RegistrarCliente(datos.Nombre, datos.Correo)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, c)
}

func (a *API) verCliente(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	c, err := a.tienda.Cliente(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, c)
}

// ---------------- CARRITO ----------------

func (a *API) verCarrito(w http.ResponseWriter, r *http.Request) {
	cliente, err := numero(r, "cliente")
	if err != nil {
		responderError(w, err)
		return
	}
	c, err := a.tienda.Carrito(cliente)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, c)
}

func (a *API) agregarAlCarrito(w http.ResponseWriter, r *http.Request) {
	cliente, err := numero(r, "cliente")
	if err != nil {
		responderError(w, err)
		return
	}
	var datos nuevoItem
	if err := leer(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	c, err := a.tienda.AgregarAlCarrito(cliente, datos.ProductoID, datos.Cantidad)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, c)
}

func (a *API) quitarDelCarrito(w http.ResponseWriter, r *http.Request) {
	cliente, err := numero(r, "cliente")
	if err != nil {
		responderError(w, err)
		return
	}
	producto, err := numero(r, "producto")
	if err != nil {
		responderError(w, err)
		return
	}
	c, err := a.tienda.QuitarDelCarrito(cliente, producto)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, c)
}

// ---------------- ENVÍOS ----------------

// listarEnvios muestra la interfaz MetodoEnvio en acción: el mismo subtotal
// da un costo distinto según la implementación.
func (a *API) listarEnvios(w http.ResponseWriter, r *http.Request) {
	subtotal := 0.0
	if texto := r.URL.Query().Get("subtotal"); texto != "" {
		s, err := strconv.ParseFloat(texto, 64)
		if err != nil || s < 0 {
			responderError(w, fmt.Errorf("%w: subtotal %q debe ser un numero positivo", errDatos, texto))
			return
		}
		subtotal = s
	}
	responder(w, http.StatusOK, tienda.Envios(subtotal))
}

// ---------------- PEDIDOS ----------------

func (a *API) confirmarPedido(w http.ResponseWriter, r *http.Request) {
	var datos nuevoPedido
	if err := leer(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.ConfirmarPedido(datos.ClienteID, datos.Envio)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, p)
}

func (a *API) listarPedidos(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	if estado != "" && estado != "confirmado" && estado != "cancelado" {
		responderError(w, fmt.Errorf("%w: estado %q (usa confirmado o cancelado)", errDatos, estado))
		return
	}
	responder(w, http.StatusOK, a.tienda.Pedidos(estado))
}

func (a *API) verPedido(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.Pedido(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, p)
}

func (a *API) cancelarPedido(w http.ResponseWriter, r *http.Request) {
	id, err := numero(r, "id")
	if err != nil {
		responderError(w, err)
		return
	}
	p, err := a.tienda.CancelarPedido(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, p)
}

// ---------------- RESUMEN ----------------

func (a *API) resumen(w http.ResponseWriter, r *http.Request) {
	responder(w, http.StatusOK, a.tienda.Resumen())
}
