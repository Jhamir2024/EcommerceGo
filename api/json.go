package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"ecommercego/carrito"
	"ecommercego/clientes"
	"ecommercego/pedidos"
	"ecommercego/productos"
)

// errDatos marca los errores de la solicitud misma (JSON mal escrito, un ID
// que no es número...). Siempre responden 400.
var errDatos = errors.New("datos invalidos")

// Lo que llega en el cuerpo de las solicitudes. Campos exportados y con
// etiqueta: encoding/json los llena a partir del JSON.

type nuevoProducto struct {
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

type cambioPrecio struct {
	Precio float64 `json:"precio"`
}

type nuevoCliente struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

type nuevoItem struct {
	ProductoID int `json:"productoId"`
	Cantidad   int `json:"cantidad"`
}

type nuevoPedido struct {
	ClienteID int    `json:"clienteId"`
	Envio     string `json:"envio"`
}

// limiteCuerpo evita que alguien envíe un cuerpo gigante y llene la memoria.
const limiteCuerpo = 1 << 20 // 1 MB

// leer convierte el JSON del cuerpo en el struct v.
// DisallowUnknownFields rechaza campos mal escritos ("precioo"), que de otro
// modo se ignorarían en silencio y el precio quedaría en 0.
func leer(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCuerpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: JSON invalido: %v", errDatos, err)
	}
	return nil
}

// responder escribe la cabecera, el código de estado y el cuerpo en JSON, en
// ese orden (después de WriteHeader ya no se pueden cambiar las cabeceras).
func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ") // JSON legible en el navegador y en la demostración
	if err := enc.Encode(v); err != nil {
		log.Println("error al escribir la respuesta:", err)
	}
}

// codigoHTTP traduce los errores de las reglas del negocio (Unidad 3) a
// códigos HTTP con errors.Is, que funciona aunque el error venga envuelto con %w.
func codigoHTTP(err error) int {
	switch {
	case errors.Is(err, productos.ErrNoExiste), errors.Is(err, clientes.ErrNoExiste),
		errors.Is(err, pedidos.ErrNoExiste), errors.Is(err, carrito.ErrNoEnCarrito):
		return http.StatusNotFound // 404: no existe
	case errors.Is(err, productos.ErrSinStock), errors.Is(err, clientes.ErrCorreoRepetido),
		errors.Is(err, pedidos.ErrCarritoVacio), errors.Is(err, pedidos.ErrYaCancelado):
		return http.StatusConflict // 409: choca con el estado actual
	default:
		return http.StatusBadRequest // 400: datos inválidos
	}
}

// responderError envía {"error": "..."} con el código que corresponde.
func responderError(w http.ResponseWriter, err error) {
	responder(w, codigoHTTP(err), map[string]string{"error": err.Error()})
}

// grabadora guarda el código de estado que el handler envió, para el registro.
type grabadora struct {
	http.ResponseWriter
	codigo int
}

func (g *grabadora) WriteHeader(codigo int) {
	g.codigo = codigo
	g.ResponseWriter.WriteHeader(codigo)
}

// registrar envuelve todas las rutas: imprime una línea por solicitud
// (método, ruta, código y tiempo). En la demostración de concurrencia se ven
// las solicitudes llegar mezcladas, cada una en su goroutine.
func registrar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabadora{ResponseWriter: w, codigo: http.StatusOK}
		siguiente.ServeHTTP(g, r)
		log.Printf("%-6s %-32s %d  %v", r.Method, r.URL.RequestURI(), g.codigo, time.Since(inicio).Round(time.Microsecond))
	})
}
