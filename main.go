// Sistema de Gestión de E-commerce · Programación Orientada a Objetos (Go) · UIDE
//
// Ejecutar desde esta carpeta:
//
//	go run .              servidor web en http://localhost:8080
//	go run . -puerto 9090 servidor web en otro puerto
//	go run . -consola     menú de consola (el del AA1 y AA2)
//
// main solo arma las piezas: la lógica vive en los paquetes.
package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"time"

	"ecommercego/api"
	"ecommercego/tienda"
)

func main() {
	consola := flag.Bool("consola", false, "abrir el menú de consola en lugar del servidor web")
	puerto := flag.String("puerto", "8080", "puerto del servidor web")
	flag.Parse()

	t, err := tienda.NewConDatosDemo()
	if err != nil {
		log.Fatal("no se pudieron cargar los datos de ejemplo: ", err)
	}

	if *consola {
		menuConsola(t)
		return
	}

	// http.Server con tiempos límite: un cliente lento no puede dejar una
	// conexión abierta para siempre. Escucha solo en "localhost": el servicio
	// no queda expuesto a la red (y Windows no pide permiso al firewall).
	servidor := &http.Server{
		Addr:              "localhost:" + *puerto,
		Handler:           api.New(t).Rutas(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("Tienda Go en http://localhost:%s  (prueba GET /productos)", *puerto)
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
