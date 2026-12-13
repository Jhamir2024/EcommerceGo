package tienda

import (
	"math"

	"ecommercego/carrito"
	"ecommercego/clientes"
	"ecommercego/pedidos"
	"ecommercego/productos"
)

// Vistas: copias de solo lectura que salen de la tienda.
//
// Las entidades (Producto, Cliente, Pedido...) tienen sus campos en minúscula
// por encapsulación, y encoding/json SOLO ve los campos exportados: si se
// enviara un *Producto, el JSON saldría vacío ({}). Por eso estos structs
// tienen campos en mayúscula y etiquetas `json:"..."` que eligen el nombre de
// cada campo en el JSON. Son copias: modificarlas no cambia la tienda.

// ProductoVista es un producto del catálogo.
type ProductoVista struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// ClienteVista es un cliente registrado.
type ClienteVista struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// ItemVista es una línea del carrito.
type ItemVista struct {
	ProductoID int     `json:"productoId"`
	Nombre     string  `json:"nombre"`
	Precio     float64 `json:"precio"`
	Cantidad   int     `json:"cantidad"`
	Subtotal   float64 `json:"subtotal"`
}

// CarritoVista es el carrito de un cliente.
type CarritoVista struct {
	ClienteID int         `json:"clienteId"`
	Cliente   string      `json:"cliente"`
	Items     []ItemVista `json:"items"`
	Subtotal  float64     `json:"subtotal"`
}

// LineaVista es una línea de un pedido (precio del momento de la compra).
type LineaVista struct {
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
	Subtotal float64 `json:"subtotal"`
}

// EnvioVista es un método de envío con su costo calculado.
type EnvioVista struct {
	Codigo      string  `json:"codigo"`
	Nombre      string  `json:"nombre"`
	Costo       float64 `json:"costo"`
	DiasEntrega int     `json:"diasEntrega"`
}

// PedidoVista es un pedido confirmado o cancelado.
type PedidoVista struct {
	ID        int          `json:"id"`
	ClienteID int          `json:"clienteId"`
	Cliente   string       `json:"cliente"`
	Lineas    []LineaVista `json:"lineas"`
	Envio     EnvioVista   `json:"envio"`
	Subtotal  float64      `json:"subtotal"`
	Total     float64      `json:"total"`
	Estado    string       `json:"estado"`
}

// ResumenVista son las cifras de ventas de la tienda.
type ResumenVista struct {
	Productos          int            `json:"productos"`
	Clientes           int            `json:"clientes"`
	PedidosConfirmados int            `json:"pedidosConfirmados"`
	PedidosCancelados  int            `json:"pedidosCancelados"`
	TotalVendido       float64        `json:"totalVendido"`
	UnidadesVendidas   map[string]int `json:"unidadesVendidas"`
}

// redondear deja 2 decimales: 0.1+0.2 da 0.30000000000000004 en float64 y en
// el JSON se vería así.
func redondear(x float64) float64 { return math.Round(x*100) / 100 }

// Funciones de conversión: se llaman siempre con el candado tomado.

func vistaProducto(p *productos.Producto) ProductoVista {
	return ProductoVista{ID: p.ID(), Nombre: p.Nombre(), Precio: p.Precio(), Stock: p.Stock()}
}

func vistaCliente(c *clientes.Cliente) ClienteVista {
	return ClienteVista{ID: c.ID(), Nombre: c.Nombre(), Correo: c.Correo()}
}

func vistaCarrito(c *carrito.Carrito) CarritoVista {
	v := CarritoVista{ClienteID: c.Cliente().ID(), Cliente: c.Cliente().Nombre(),
		Items: []ItemVista{}, Subtotal: redondear(c.Subtotal())}
	for _, it := range c.Items() {
		p := it.Producto()
		v.Items = append(v.Items, ItemVista{ProductoID: p.ID(), Nombre: p.Nombre(),
			Precio: p.Precio(), Cantidad: it.Cantidad(), Subtotal: redondear(it.Subtotal())})
	}
	return v
}

func vistaEnvio(m pedidos.MetodoEnvio, subtotal float64) EnvioVista {
	return EnvioVista{Codigo: pedidos.CodigoDe(m), Nombre: m.Nombre(),
		Costo: m.Costo(subtotal), DiasEntrega: m.DiasEntrega()}
}

func vistaPedido(p *pedidos.Pedido) PedidoVista {
	v := PedidoVista{ID: p.ID(), ClienteID: p.Cliente().ID(), Cliente: p.Cliente().Nombre(),
		Lineas: []LineaVista{}, Envio: vistaEnvio(p.Envio(), p.Subtotal()),
		Subtotal: redondear(p.Subtotal()), Total: redondear(p.Total()), Estado: string(p.Estado())}
	for _, l := range p.Lineas() {
		v.Lineas = append(v.Lineas, LineaVista{Nombre: l.Nombre(), Precio: l.PrecioUnitario(),
			Cantidad: l.Cantidad(), Subtotal: redondear(l.Subtotal())})
	}
	return v
}
