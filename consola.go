package main

// Menú de consola del AA1 y AA2. Ahora usa los mismos métodos de tienda.Tienda
// que los servicios web: hay una sola lógica y dos formas de usarla.

import (
	"fmt"

	"ecommercego/entrada"
	"ecommercego/tienda"
)

func menuConsola(t *tienda.Tienda) {
	for {
		mostrarMenu()
		opcion, err := entrada.LeerEntero("Elige: ")
		if err != nil {
			fmt.Println("Escribe un numero del menu")
			continue
		}
		switch opcion {
		case 1:
			opcionAgregarProducto(t)
		case 2:
			opcionVerCatalogo(t)
		case 3:
			opcionBuscarProducto(t)
		case 4:
			opcionCambiarPrecio(t)
		case 5:
			opcionEliminarProducto(t)
		case 6:
			opcionRegistrarCliente(t)
		case 7:
			opcionVerClientes(t)
		case 8:
			opcionAgregarAlCarrito(t)
		case 9:
			opcionVerCarrito(t)
		case 10:
			opcionQuitarDelCarrito(t)
		case 11:
			opcionConfirmarPedido(t)
		case 12:
			opcionVerPedidos(t)
		case 13:
			opcionCancelarPedido(t)
		case 0:
			fmt.Println("Gracias, hasta pronto")
			return
		default:
			fmt.Println("Esa opcion no existe")
		}
	}
}

func mostrarMenu() {
	fmt.Println("\n========== TIENDA GO ==========")
	fmt.Println(" PRODUCTOS   1) Agregar   2) Ver catalogo   3) Buscar")
	fmt.Println("             4) Cambiar precio   5) Eliminar")
	fmt.Println(" CLIENTES    6) Registrar   7) Ver clientes")
	fmt.Println(" CARRITO     8) Agregar   9) Ver carrito   10) Quitar")
	fmt.Println(" PEDIDOS    11) Confirmar  12) Ver pedidos  13) Cancelar")
	fmt.Println("             0) Salir")
}

// mostrarError imprime el error si lo hay y devuelve true para cortar la opción.
func mostrarError(err error) bool {
	if err != nil {
		fmt.Println("Error:", err)
		return true
	}
	return false
}

// leerNumero pide un entero y avisa si lo escrito no es un número.
func leerNumero(mensaje string) (int, bool) {
	n, err := entrada.LeerEntero(mensaje)
	if err != nil {
		fmt.Println("Error: debes escribir un numero entero")
		return 0, false
	}
	return n, true
}

func imprimirProducto(p tienda.ProductoVista) {
	fmt.Printf("#%d %-22s $%7.2f  stock: %d\n", p.ID, p.Nombre, p.Precio, p.Stock)
}

func imprimirCarrito(c tienda.CarritoVista) {
	fmt.Println("--- CARRITO de", c.Cliente, "---")
	if len(c.Items) == 0 {
		fmt.Println("(vacio)")
		return
	}
	for _, it := range c.Items {
		fmt.Printf("#%d %-22s x%d  $%.2f\n", it.ProductoID, it.Nombre, it.Cantidad, it.Subtotal)
	}
	fmt.Printf("Subtotal: $%.2f\n", c.Subtotal)
}

// ---------------- PRODUCTOS ----------------

func opcionAgregarProducto(t *tienda.Tienda) {
	nombre := entrada.LeerTexto("Nombre: ")
	precio, err := entrada.LeerDecimal("Precio: ")
	if err != nil {
		fmt.Println("Error: el precio debe ser un numero")
		return
	}
	stock, ok := leerNumero("Stock: ")
	if !ok {
		return
	}
	p, err := t.AgregarProducto(nombre, precio, stock)
	if mostrarError(err) {
		return
	}
	fmt.Print("Producto agregado: ")
	imprimirProducto(p)
}

func opcionVerCatalogo(t *tienda.Tienda) {
	fmt.Println("--- CATALOGO ---")
	lista := t.Productos()
	if len(lista) == 0 {
		fmt.Println("(no hay productos)")
	}
	for _, p := range lista {
		imprimirProducto(p)
	}
}

func opcionBuscarProducto(t *tienda.Tienda) {
	id, ok := leerNumero("ID del producto: ")
	if !ok {
		return
	}
	p, err := t.Producto(id)
	if mostrarError(err) {
		return
	}
	imprimirProducto(p)
}

func opcionCambiarPrecio(t *tienda.Tienda) {
	id, ok := leerNumero("ID del producto: ")
	if !ok {
		return
	}
	precio, err := entrada.LeerDecimal("Nuevo precio: ")
	if err != nil {
		fmt.Println("Error: el precio debe ser un numero")
		return
	}
	p, err := t.CambiarPrecio(id, precio)
	if mostrarError(err) {
		return
	}
	fmt.Print("Precio actualizado: ")
	imprimirProducto(p)
}

func opcionEliminarProducto(t *tienda.Tienda) {
	id, ok := leerNumero("ID del producto: ")
	if !ok {
		return
	}
	if !mostrarError(t.EliminarProducto(id)) {
		fmt.Println("Producto eliminado")
	}
}

// ---------------- CLIENTES ----------------

func opcionRegistrarCliente(t *tienda.Tienda) {
	nombre := entrada.LeerTexto("Nombre: ")
	correo := entrada.LeerTexto("Correo: ")
	c, err := t.RegistrarCliente(nombre, correo)
	if mostrarError(err) {
		return
	}
	fmt.Printf("Cliente registrado: #%d %s <%s>\n", c.ID, c.Nombre, c.Correo)
}

func opcionVerClientes(t *tienda.Tienda) {
	fmt.Println("--- CLIENTES ---")
	for _, c := range t.Clientes() {
		fmt.Printf("#%d %s <%s>\n", c.ID, c.Nombre, c.Correo)
	}
}

// ---------------- CARRITO ----------------

func opcionAgregarAlCarrito(t *tienda.Tienda) {
	clienteID, ok := leerNumero("ID del cliente: ")
	if !ok {
		return
	}
	productoID, ok := leerNumero("ID del producto: ")
	if !ok {
		return
	}
	unidades, ok := leerNumero("Unidades: ")
	if !ok {
		return
	}
	c, err := t.AgregarAlCarrito(clienteID, productoID, unidades)
	if mostrarError(err) {
		return
	}
	imprimirCarrito(c)
}

func opcionVerCarrito(t *tienda.Tienda) {
	clienteID, ok := leerNumero("ID del cliente: ")
	if !ok {
		return
	}
	c, err := t.Carrito(clienteID)
	if mostrarError(err) {
		return
	}
	imprimirCarrito(c)
}

func opcionQuitarDelCarrito(t *tienda.Tienda) {
	clienteID, ok := leerNumero("ID del cliente: ")
	if !ok {
		return
	}
	productoID, ok := leerNumero("ID del producto: ")
	if !ok {
		return
	}
	c, err := t.QuitarDelCarrito(clienteID, productoID)
	if mostrarError(err) {
		return
	}
	imprimirCarrito(c)
}

// ---------------- PEDIDOS ----------------

func opcionConfirmarPedido(t *tienda.Tienda) {
	clienteID, ok := leerNumero("ID del cliente: ")
	if !ok {
		return
	}
	c, err := t.Carrito(clienteID)
	if mostrarError(err) {
		return
	}
	if len(c.Items) == 0 {
		fmt.Println("Error: el carrito esta vacio")
		return
	}
	// Polimorfismo: cada método de envío calcula su costo para el mismo subtotal.
	envios := tienda.Envios(c.Subtotal)
	fmt.Printf("Subtotal: $%.2f. Elige el envio:\n", c.Subtotal)
	for i, e := range envios {
		fmt.Printf("  %d) %-17s $%.2f  (%d dia(s))\n", i+1, e.Nombre, e.Costo, e.DiasEntrega)
	}
	n, ok := leerNumero("Envio: ")
	if !ok {
		return
	}
	if n < 1 || n > len(envios) {
		fmt.Println("Error: ese metodo de envio no existe")
		return
	}
	p, err := t.ConfirmarPedido(clienteID, envios[n-1].Codigo)
	if mostrarError(err) {
		return
	}
	fmt.Printf("Pedido %d confirmado. Total a pagar: $%.2f\n", p.ID, p.Total)
}

func opcionVerPedidos(t *tienda.Tienda) {
	fmt.Println("--- PEDIDOS ---")
	lista := t.Pedidos("")
	if len(lista) == 0 {
		fmt.Println("(no hay pedidos)")
	}
	for _, p := range lista {
		fmt.Printf("Pedido %d | %s | %d producto(s) | envio %s $%.2f | total $%.2f | %s\n",
			p.ID, p.Cliente, len(p.Lineas), p.Envio.Nombre, p.Envio.Costo, p.Total, p.Estado)
	}
	fmt.Printf("Total vendido: $%.2f\n", t.Resumen().TotalVendido)
}

func opcionCancelarPedido(t *tienda.Tienda) {
	id, ok := leerNumero("ID del pedido: ")
	if !ok {
		return
	}
	if _, err := t.CancelarPedido(id); !mostrarError(err) {
		fmt.Println("Pedido cancelado y stock devuelto")
	}
}
