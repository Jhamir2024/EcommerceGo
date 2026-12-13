// Package tienda reúne todo el sistema (catálogo, clientes, carritos y pedidos)
// y lo protege para que varias personas lo usen AL MISMO TIEMPO.
//
// Unidad 4 (concurrencia): el servidor web atiende cada solicitud en su propia
// goroutine. Si dos clientes compran el último teclado a la vez, los dos
// podrían leer "stock 1" antes de que el otro lo descuente y se venderían dos
// teclados que no existen. Para evitarlo, TODOS los métodos públicos de Tienda
// toman el candado (sync.Mutex) antes de tocar los datos y lo sueltan al final
// con defer: así las operaciones se hacen una detrás de otra.
//
// Los métodos devuelven Vistas (copias con los datos ya leídos), nunca los
// punteros internos: así nadie puede leer o cambiar un producto fuera del
// candado.
package tienda

import (
	"errors"
	"sync"

	"ecommercego/carrito"
	"ecommercego/clientes"
	"ecommercego/pedidos"
	"ecommercego/productos"
)

// Tienda es el sistema completo. El candado mu protege a los cuatro campos.
type Tienda struct {
	mu       sync.Mutex
	catalogo *productos.Catalogo
	clientes *clientes.Registro
	carritos map[int]*carrito.Carrito // un carrito por ID de cliente
	pedidos  *pedidos.Gestor
}

// New crea una tienda vacía con todo inicializado.
func New() *Tienda {
	return &Tienda{
		catalogo: productos.NewCatalogo(),
		clientes: clientes.NewRegistro(),
		carritos: make(map[int]*carrito.Carrito),
		pedidos:  pedidos.NewGestor(),
	}
}

// NewConDatosDemo crea una tienda con productos y un cliente de ejemplo, para
// probar el sistema enseguida (lo usan el servidor y el menú de consola).
func NewConDatosDemo() (*Tienda, error) {
	t := New()
	demo := []struct {
		nombre string
		precio float64
		stock  int
	}{
		{"Audifonos Bluetooth", 25.00, 10},
		{"Mouse inalambrico", 12.50, 20},
		{"Teclado mecanico", 45.90, 5},
		{"Monitor 24 pulgadas", 159.99, 3},
	}
	for _, d := range demo {
		if _, err := t.AgregarProducto(d.nombre, d.precio, d.stock); err != nil {
			return nil, err
		}
	}
	if _, err := t.RegistrarCliente("Ana Torres", "ana@correo.com"); err != nil {
		return nil, err
	}
	return t, nil
}

// ---------------- PRODUCTOS ----------------

// AgregarProducto crea un producto nuevo en el catálogo.
func (t *Tienda) AgregarProducto(nombre string, precio float64, stock int) (ProductoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, err := t.catalogo.Agregar(nombre, precio, stock)
	if err != nil {
		return ProductoVista{}, err
	}
	return vistaProducto(p), nil
}

// Productos devuelve el catálogo ordenado por ID.
func (t *Tienda) Productos() []ProductoVista {
	t.mu.Lock()
	defer t.mu.Unlock()
	lista := []ProductoVista{} // vacío y no nil: en JSON sale [] y no null
	for _, p := range t.catalogo.Listar() {
		lista = append(lista, vistaProducto(p))
	}
	return lista
}

// Producto devuelve un producto por su ID.
func (t *Tienda) Producto(id int) (ProductoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, err := t.catalogo.Buscar(id)
	if err != nil {
		return ProductoVista{}, err
	}
	return vistaProducto(p), nil
}

// CambiarPrecio actualiza el precio; el setter del producto lo valida.
func (t *Tienda) CambiarPrecio(id int, precio float64) (ProductoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, err := t.catalogo.Buscar(id)
	if err != nil {
		return ProductoVista{}, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return ProductoVista{}, err
	}
	return vistaProducto(p), nil
}

// EliminarProducto lo quita del catálogo y también de todos los carritos.
// Sin este segundo paso, un carrito seguiría apuntando al producto borrado y
// se podría comprar algo que ya no está a la venta (ver "Errores encontrados"
// en el README).
func (t *Tienda) EliminarProducto(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.catalogo.Eliminar(id); err != nil {
		return err
	}
	for _, c := range t.carritos {
		if err := c.Quitar(id); err != nil && !errors.Is(err, carrito.ErrNoEnCarrito) {
			return err
		}
	}
	return nil
}

// ---------------- CLIENTES ----------------

// RegistrarCliente crea un cliente nuevo (rechaza correos repetidos).
func (t *Tienda) RegistrarCliente(nombre, correo string) (ClienteVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.clientes.Registrar(nombre, correo)
	if err != nil {
		return ClienteVista{}, err
	}
	return vistaCliente(c), nil
}

// Clientes devuelve todos los clientes ordenados por ID.
func (t *Tienda) Clientes() []ClienteVista {
	t.mu.Lock()
	defer t.mu.Unlock()
	lista := []ClienteVista{}
	for _, c := range t.clientes.Listar() {
		lista = append(lista, vistaCliente(c))
	}
	return lista
}

// Cliente devuelve un cliente por su ID.
func (t *Tienda) Cliente(id int) (ClienteVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.clientes.Buscar(id)
	if err != nil {
		return ClienteVista{}, err
	}
	return vistaCliente(c), nil
}

// ---------------- CARRITO ----------------

// carritoDe devuelve el carrito del cliente; si aún no tiene uno, lo crea.
// Es interno (minúscula) y se llama SIEMPRE con mu ya tomado: si tomara el
// candado otra vez, el programa se quedaría esperándose a sí mismo (deadlock),
// porque sync.Mutex no es reentrante.
func (t *Tienda) carritoDe(clienteID int) (*carrito.Carrito, error) {
	cli, err := t.clientes.Buscar(clienteID)
	if err != nil {
		return nil, err
	}
	c, ok := t.carritos[clienteID]
	if !ok {
		c = carrito.New(cli)
		t.carritos[clienteID] = c
	}
	return c, nil
}

// AgregarAlCarrito suma unidades de un producto al carrito del cliente.
func (t *Tienda) AgregarAlCarrito(clienteID, productoID, unidades int) (CarritoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.carritoDe(clienteID)
	if err != nil {
		return CarritoVista{}, err
	}
	p, err := t.catalogo.Buscar(productoID)
	if err != nil {
		return CarritoVista{}, err
	}
	if err := c.Agregar(p, unidades); err != nil {
		return CarritoVista{}, err
	}
	return vistaCarrito(c), nil
}

// Carrito devuelve el carrito del cliente (vacío si aún no agregó nada).
func (t *Tienda) Carrito(clienteID int) (CarritoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.carritoDe(clienteID)
	if err != nil {
		return CarritoVista{}, err
	}
	return vistaCarrito(c), nil
}

// QuitarDelCarrito elimina un producto del carrito del cliente.
func (t *Tienda) QuitarDelCarrito(clienteID, productoID int) (CarritoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.carritoDe(clienteID)
	if err != nil {
		return CarritoVista{}, err
	}
	if err := c.Quitar(productoID); err != nil {
		return CarritoVista{}, err
	}
	return vistaCarrito(c), nil
}

// ---------------- PEDIDOS ----------------

// ConfirmarPedido convierte el carrito del cliente en un pedido.
// codigoEnvio es "estandar", "express" o "retiro".
//
// Aquí está la sección crítica más importante: revisar el stock y descontarlo
// ocurre dentro del mismo Lock. Ninguna otra compra puede colarse en medio.
func (t *Tienda) ConfirmarPedido(clienteID int, codigoEnvio string) (PedidoVista, error) {
	envio, err := pedidos.BuscarMetodo(codigoEnvio)
	if err != nil {
		return PedidoVista{}, err // no toca datos compartidos: no necesita candado
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	c, err := t.carritoDe(clienteID)
	if err != nil {
		return PedidoVista{}, err
	}
	p, err := t.pedidos.Confirmar(c, envio)
	if err != nil {
		return PedidoVista{}, err
	}
	return vistaPedido(p), nil
}

// Pedidos devuelve el historial; con estado "confirmado" o "cancelado" filtra.
func (t *Tienda) Pedidos(estado string) []PedidoVista {
	t.mu.Lock()
	defer t.mu.Unlock()
	lista := []PedidoVista{}
	for _, p := range t.pedidos.Listar() {
		if estado == "" || string(p.Estado()) == estado {
			lista = append(lista, vistaPedido(p))
		}
	}
	return lista
}

// Pedido devuelve un pedido por su ID.
func (t *Tienda) Pedido(id int) (PedidoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, err := t.pedidos.Buscar(id)
	if err != nil {
		return PedidoVista{}, err
	}
	return vistaPedido(p), nil
}

// CancelarPedido anula un pedido y devuelve el stock de sus productos.
func (t *Tienda) CancelarPedido(id int) (PedidoVista, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.pedidos.Cancelar(id); err != nil {
		return PedidoVista{}, err
	}
	p, err := t.pedidos.Buscar(id)
	if err != nil {
		return PedidoVista{}, err
	}
	return vistaPedido(p), nil
}

// Resumen calcula las ventas. Todo se lee dentro de un solo Lock, así los
// números salen del mismo instante y cuadran entre sí.
func (t *Tienda) Resumen() ResumenVista {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := ResumenVista{Productos: len(t.catalogo.Listar()), Clientes: len(t.clientes.Listar()),
		UnidadesVendidas: map[string]int{}}
	for _, p := range t.pedidos.Listar() {
		if p.Estado() == pedidos.Cancelado {
			r.PedidosCancelados++
			continue
		}
		r.PedidosConfirmados++
		for _, l := range p.Lineas() {
			r.UnidadesVendidas[l.Nombre()] += l.Cantidad()
		}
	}
	r.TotalVendido = redondear(t.pedidos.TotalVendido())
	return r
}

// Envios lista los métodos de envío con su costo para un subtotal dado.
// No toca datos compartidos (los métodos no cambian), por eso no usa el candado.
func Envios(subtotal float64) []EnvioVista {
	lista := []EnvioVista{}
	for _, m := range pedidos.MetodosDisponibles() {
		lista = append(lista, vistaEnvio(m, subtotal))
	}
	return lista
}
