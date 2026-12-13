// Simulador de compras simultáneas (Unidad 4: goroutines, WaitGroup y canales).
//
// Con el servidor encendido (go run .), en OTRA terminal:
//
//	go run ./cmd/simulador                       20 compradores, producto 3
//	go run ./cmd/simulador -compradores 50 -producto 4
//
// Cada comprador es una goroutine: se registra y pone 1 unidad del producto
// en su carrito; cuando TODOS están listos, confirman la compra a la vez.
// Si hay 5 unidades y 20 compradores, deben venderse EXACTAMENTE 5: el resto
// recibe 409 (sin stock). Si el Mutex de la tienda no existiera, varias
// goroutines leerían el mismo stock a la vez y se venderían unidades de más.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// resultado es lo que cada goroutine envía por el canal al terminar.
type resultado struct {
	comprador int
	codigo    int // código HTTP de la confirmación
	detalle   string
}

type producto struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Stock  int    `json:"stock"`
}

var cliente = &http.Client{Timeout: 10 * time.Second}

// enviar hace una solicitud con cuerpo JSON y decodifica la respuesta en destino.
func enviar(metodo, url string, cuerpo any, destino any) (int, error) {
	var datos bytes.Buffer
	if cuerpo != nil {
		if err := json.NewEncoder(&datos).Encode(cuerpo); err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequest(metodo, url, &datos)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := cliente.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if destino != nil {
		if err := json.NewDecoder(resp.Body).Decode(destino); err != nil {
			return resp.StatusCode, err
		}
	}
	return resp.StatusCode, nil
}

// preparar registra al comprador y pone 1 unidad en su carrito.
// Devuelve el ID del cliente. El carrito no reserva stock: todos pueden hacerlo.
func preparar(base string, n, productoID int, marca int64) (int, error) {
	var c struct {
		ID int `json:"id"`
	}
	correo := fmt.Sprintf("comprador%d.%d@demo.com", n, marca) // único en cada corrida
	codigo, err := enviar("POST", base+"/clientes",
		map[string]string{"nombre": fmt.Sprintf("Comprador %d", n), "correo": correo}, &c)
	if err != nil || codigo != http.StatusCreated {
		return 0, fmt.Errorf("registro: codigo %d %v", codigo, err)
	}
	codigo, err = enviar("POST", fmt.Sprintf("%s/carritos/%d/items", base, c.ID),
		map[string]int{"productoId": productoID, "cantidad": 1}, nil)
	if err != nil || codigo != http.StatusOK {
		return 0, fmt.Errorf("carrito: codigo %d %v", codigo, err)
	}
	return c.ID, nil
}

// confirmar envía la compra. Es el momento de la "carrera".
func confirmar(base string, n, clienteID int) resultado {
	var resp map[string]any
	codigo, err := enviar("POST", base+"/pedidos",
		map[string]any{"clienteId": clienteID, "envio": "retiro"}, &resp)
	if err != nil {
		return resultado{n, codigo, err.Error()}
	}
	if codigo == http.StatusCreated {
		return resultado{n, codigo, fmt.Sprintf("pedido %v confirmado", resp["id"])}
	}
	return resultado{n, codigo, fmt.Sprint(resp["error"])}
}

func main() {
	base := flag.String("url", "http://localhost:8080", "dirección del servidor")
	compradores := flag.Int("compradores", 20, "cuántos compradores simultáneos")
	productoID := flag.Int("producto", 3, "ID del producto que todos quieren comprar")
	flag.Parse()

	var antes producto
	codigo, err := enviar("GET", fmt.Sprintf("%s/productos/%d", *base, *productoID), nil, &antes)
	if err != nil || codigo != http.StatusOK {
		log.Fatalf("no se pudo leer el producto %d (¿está encendido el servidor con go run .?): %v", *productoID, err)
	}
	fmt.Printf("Producto: %s · stock inicial: %d · compradores simultáneos: %d\n\n",
		antes.Nombre, antes.Stock, *compradores)

	resultados := make(chan resultado, *compradores) // con búfer: nadie se bloquea al enviar
	salida := make(chan struct{})                    // "línea de salida": al cerrarlo, todos confirman
	var preparados, terminados sync.WaitGroup
	marca := time.Now().UnixNano()

	for i := 1; i <= *compradores; i++ {
		preparados.Add(1)
		terminados.Add(1)
		go func(n int) {
			defer terminados.Done()
			id, err := preparar(*base, n, *productoID, marca)
			preparados.Done() // avisa que ya está listo (aunque haya fallado)
			if err != nil {
				resultados <- resultado{n, 0, err.Error()}
				return
			}
			<-salida // espera la señal: todos confirman al mismo tiempo
			resultados <- confirmar(*base, n, id)
		}(i)
	}

	preparados.Wait()
	fmt.Printf("%d compradores con el producto en el carrito. ¡Todos confirman a la vez!\n\n", *compradores)
	inicio := time.Now()
	close(salida)

	// Una goroutine aparte espera a todas y cierra el canal: así el range de
	// abajo termina cuando ya no llegan más resultados.
	go func() {
		terminados.Wait()
		close(resultados)
	}()

	vendidos, rechazados, otros := 0, 0, 0
	for r := range resultados {
		switch r.codigo {
		case http.StatusCreated:
			vendidos++
			fmt.Printf("  comprador %2d  201  %s\n", r.comprador, r.detalle)
		case http.StatusConflict:
			rechazados++
			fmt.Printf("  comprador %2d  409  %s\n", r.comprador, r.detalle)
		default:
			otros++
			fmt.Printf("  comprador %2d  %d  %s\n", r.comprador, r.codigo, r.detalle)
		}
	}

	var despues producto
	if _, err := enviar("GET", fmt.Sprintf("%s/productos/%d", *base, *productoID), nil, &despues); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nTiempo total: %v\n", time.Since(inicio).Round(time.Millisecond))
	fmt.Printf("Vendidos: %d · Rechazados por stock (409): %d · Otros: %d\n", vendidos, rechazados, otros)
	fmt.Printf("Stock: %d antes → %d después\n", antes.Stock, despues.Stock)

	esperado := min(antes.Stock, *compradores)
	if vendidos == esperado && despues.Stock == antes.Stock-vendidos && otros == 0 {
		fmt.Println("CORRECTO: no se vendió ni una unidad de más y el stock cuadra.")
	} else {
		fmt.Println("ERROR: las cifras no cuadran.")
	}
}
