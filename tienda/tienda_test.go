package tienda

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"ecommercego/carrito"
	"ecommercego/clientes"
	"ecommercego/pedidos"
	"ecommercego/productos"
)

// nueva crea una tienda con un producto (stock indicado) y un cliente.
func nueva(t *testing.T, stock int) *Tienda {
	t.Helper()
	ti := New()
	if _, err := ti.AgregarProducto("Teclado", 45.90, stock); err != nil {
		t.Fatal(err)
	}
	if _, err := ti.RegistrarCliente("Ana", "ana@correo.com"); err != nil {
		t.Fatal(err)
	}
	return ti
}

func TestFlujoCompletoDeCompra(t *testing.T) {
	ti := nueva(t, 5)
	if _, err := ti.AgregarAlCarrito(1, 1, 2); err != nil {
		t.Fatal(err)
	}
	p, err := ti.ConfirmarPedido(1, "estandar")
	if err != nil {
		t.Fatal(err)
	}
	// 2 x 45.90 = 91.80, supera $50: el envío estándar es gratis.
	if p.Total != 91.80 || p.Envio.Costo != 0 || p.Estado != "confirmado" {
		t.Errorf("pedido inesperado: %+v", p)
	}
	if prod, _ := ti.Producto(1); prod.Stock != 3 {
		t.Errorf("stock esperado 3, llegó %d", prod.Stock)
	}
	if c, _ := ti.Carrito(1); len(c.Items) != 0 {
		t.Error("el carrito debía quedar vacío después de confirmar")
	}
}

func TestCancelarDevuelveStock(t *testing.T) {
	ti := nueva(t, 5)
	ti.AgregarAlCarrito(1, 1, 3)
	p, _ := ti.ConfirmarPedido(1, "express")
	if _, err := ti.CancelarPedido(p.ID); err != nil {
		t.Fatal(err)
	}
	if prod, _ := ti.Producto(1); prod.Stock != 5 {
		t.Errorf("stock esperado 5 tras cancelar, llegó %d", prod.Stock)
	}
	if _, err := ti.CancelarPedido(p.ID); !errors.Is(err, pedidos.ErrYaCancelado) {
		t.Errorf("cancelar dos veces debía dar ErrYaCancelado, llegó %v", err)
	}
	if r := ti.Resumen(); r.TotalVendido != 0 || r.PedidosCancelados != 1 {
		t.Errorf("resumen inesperado: %+v", r)
	}
}

// Las vistas son copias: cambiarlas no modifica la tienda (encapsulación).
func TestVistasSonCopias(t *testing.T) {
	ti := nueva(t, 5)
	lista := ti.Productos()
	lista[0].Stock = 999
	lista[0].Precio = -1
	if p, _ := ti.Producto(1); p.Stock != 5 || p.Precio != 45.90 {
		t.Errorf("la vista modificó la tienda: %+v", p)
	}
}

// Errores esperados: cada regla devuelve su error base, comparable con errors.Is.
func TestErroresDeReglas(t *testing.T) {
	ti := nueva(t, 1)
	casos := []struct {
		nombre string
		err    error
		base   error
	}{
		{"producto inexistente", errDe(ti.Producto(99)), productos.ErrNoExiste},
		{"precio negativo", errDe(ti.CambiarPrecio(1, -3)), productos.ErrPrecio},
		{"cliente inexistente", errDe(ti.Carrito(42)), clientes.ErrNoExiste},
		{"correo repetido", errDe(ti.RegistrarCliente("Otra", "ANA@correo.com")), clientes.ErrCorreoRepetido},
		{"más que el stock", errDe(ti.AgregarAlCarrito(1, 1, 2)), productos.ErrSinStock},
		{"carrito vacío", errDe(ti.ConfirmarPedido(1, "retiro")), pedidos.ErrCarritoVacio},
		{"envío inexistente", errDe(ti.ConfirmarPedido(1, "dron")), pedidos.ErrEnvioInvalido},
		{"quitar lo que no está", errDe(ti.QuitarDelCarrito(1, 1)), carrito.ErrNoEnCarrito},
		{"pedido inexistente", errDe(ti.Pedido(7)), pedidos.ErrNoExiste},
	}
	for _, c := range casos {
		if !errors.Is(c.err, c.base) {
			t.Errorf("%s: esperado %v, llegó %v", c.nombre, c.base, c.err)
		}
	}
}

// errDe descarta el valor y se queda con el error (para la tabla de arriba).
func errDe[T any](_ T, err error) error { return err }

// Error encontrado y corregido: al eliminar un producto seguía en los carritos
// y se podía comprar. Ahora EliminarProducto también lo quita de ellos.
func TestEliminarProductoLoQuitaDeLosCarritos(t *testing.T) {
	ti := nueva(t, 5)
	ti.AgregarAlCarrito(1, 1, 1)
	if err := ti.EliminarProducto(1); err != nil {
		t.Fatal(err)
	}
	if c, _ := ti.Carrito(1); len(c.Items) != 0 {
		t.Errorf("el producto eliminado sigue en el carrito: %+v", c.Items)
	}
	if _, err := ti.ConfirmarPedido(1, "retiro"); !errors.Is(err, pedidos.ErrCarritoVacio) {
		t.Errorf("no debía poder comprarse un producto eliminado: %v", err)
	}
}

// CONCURRENCIA: 50 compradores tienen el producto en su carrito (stock 10) y
// confirman EXACTAMENTE al mismo tiempo. Deben venderse 10 y el stock debe
// quedar en 0, nunca negativo. Ejecutar con: go test -race ./tienda
func TestComprasSimultaneasNoVendenDeMas(t *testing.T) {
	const stock, compradores = 10, 50
	ti := New()
	ti.AgregarProducto("Monitor", 159.99, stock)
	for i := 1; i <= compradores; i++ {
		if _, err := ti.RegistrarCliente(fmt.Sprintf("C%d", i), fmt.Sprintf("c%d@correo.com", i)); err != nil {
			t.Fatal(err)
		}
		// El carrito no reserva stock: los 50 pueden tener 1 unidad en el carrito.
		if _, err := ti.AgregarAlCarrito(i, 1, 1); err != nil {
			t.Fatal(err)
		}
	}

	salida := make(chan struct{}) // "línea de salida": al cerrarlo, todos arrancan
	var wg sync.WaitGroup
	var mu sync.Mutex // protege los contadores de la prueba misma
	vendidos, sinStock := 0, 0
	for id := 1; id <= compradores; id++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-salida // espera la señal para que todos confirmen a la vez
			_, err := ti.ConfirmarPedido(id, "retiro")
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				vendidos++
			case errors.Is(err, productos.ErrSinStock):
				sinStock++
			default:
				t.Errorf("error inesperado: %v", err)
			}
		}()
	}
	close(salida)
	wg.Wait()

	p, _ := ti.Producto(1)
	if vendidos != stock || sinStock != compradores-stock || p.Stock != 0 {
		t.Errorf("vendidos=%d sinStock=%d stockFinal=%d; esperado %d, %d, 0",
			vendidos, sinStock, p.Stock, stock, compradores-stock)
	}
	if r := ti.Resumen(); r.PedidosConfirmados != stock {
		t.Errorf("el historial tiene %d pedidos, esperado %d", r.PedidosConfirmados, stock)
	}
}

// CONCURRENCIA: lecturas y escrituras mezcladas. Si algún método olvidara el
// Lock, go test -race lo detectaría aquí ("DATA RACE").
func TestLecturasYEscriturasMezcladas(t *testing.T) {
	ti := nueva(t, 1000)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); ti.Productos(); ti.Resumen() }()
		go func() { defer wg.Done(); ti.CambiarPrecio(1, float64(10+i)) }()
		go func() {
			defer wg.Done()
			ti.RegistrarCliente(fmt.Sprintf("N%d", i), fmt.Sprintf("n%d@correo.com", i))
		}()
	}
	wg.Wait()
	if got := len(ti.Clientes()); got != 101 {
		t.Errorf("clientes esperados 101, llegaron %d (se perdieron registros)", got)
	}
}
