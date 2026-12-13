# Tienda Go · Sistema de Gestión de E-commerce

Proyecto final del curso Programación Orientada a Objetos (Go) · UIDE
Evaluación en Contacto con el Docente: Generación de Servicios Web del Sistema

| Dato | Valor |
|---|---|
| Autor | Jhamir Rivera Mendoza |
| Carrera | Ingeniería en Ciberseguridad · UIDE |
| Modalidad | Individual |
| Fecha | 13 de diciembre de 2026 |
| Lenguaje | Go 1.22 o superior (probado con Go 1.26) |

## Objetivo

Permitir que una tienda en línea pequeña gestione su catálogo de productos, sus clientes, el carrito de compras y los pedidos (con control de stock, métodos de envío y total de ventas) a través de **18 servicios web que reciben y responden JSON**. El sistema atiende a varios clientes al mismo tiempo sin vender stock que no existe.

Es el mismo sistema del Aprendizaje Autónomo 1 (planeación con funciones y paquetes) y del Aprendizaje Autónomo 2 (structs, encapsulación, errores e interfaces). En esta entrega se le agregan la capa web y la concurrencia.

## Cómo ejecutarlo

```bash
go build ./...                 # comprueba que todo compila
go test ./...                  # ejecuta las 21 pruebas
go test -race ./...            # las mismas pruebas con el detector de carreras (necesita gcc)
go run .                       # servidor web en http://localhost:8080
go run . -consola              # menú de consola del AA1 y AA2
go run ./cmd/simulador         # (con el servidor encendido) 20 compras simultáneas
```

El sistema arranca con 4 productos y 1 cliente de ejemplo (Ana Torres, ID 1).

Para probar los servicios uno por uno, abre `demo.http` en VS Code con la extensión REST Client y pulsa "Send Request". También se puede usar curl:

```bash
curl http://localhost:8080/productos
curl -X POST http://localhost:8080/carritos/1/items -d '{"productoId":2,"cantidad":2}'
curl -X POST http://localhost:8080/pedidos -d '{"clienteId":1,"envio":"express"}'
```

## Servicios web

| # | Método y ruta | Qué hace | JSON de entrada | Respuestas |
|---|---|---|---|---|
| 1 | `GET /productos` | Ver el catálogo | | 200 |
| 2 | `POST /productos` | Crear un producto | `{"nombre":"Webcam","precio":30,"stock":4}` | 201 · 400 |
| 3 | `GET /productos/{id}` | Buscar un producto | | 200 · 400 · 404 |
| 4 | `PUT /productos/{id}` | Cambiar el precio | `{"precio":27.5}` | 200 · 400 · 404 |
| 5 | `DELETE /productos/{id}` | Eliminar un producto (y quitarlo de los carritos) | | 204 · 404 |
| 6 | `GET /clientes` | Ver los clientes | | 200 |
| 7 | `POST /clientes` | Registrar un cliente | `{"nombre":"Luis","correo":"luis@correo.com"}` | 201 · 400 · 409 |
| 8 | `GET /clientes/{id}` | Ver un cliente | | 200 · 404 |
| 9 | `GET /carritos/{cliente}` | Ver el carrito | | 200 · 404 |
| 10 | `POST /carritos/{cliente}/items` | Agregar al carrito | `{"productoId":2,"cantidad":2}` | 200 · 400 · 404 · 409 |
| 11 | `DELETE /carritos/{cliente}/items/{producto}` | Quitar del carrito | | 200 · 404 |
| 12 | `GET /envios?subtotal=40` | Costo de cada método de envío | | 200 · 400 |
| 13 | `POST /pedidos` | Confirmar la compra | `{"clienteId":1,"envio":"express"}` | 201 · 400 · 404 · 409 |
| 14 | `GET /pedidos?estado=confirmado` | Historial (filtro opcional) | | 200 · 400 |
| 15 | `GET /pedidos/{id}` | Ver un pedido | | 200 · 404 |
| 16 | `PUT /pedidos/{id}/cancelar` | Cancelar y devolver el stock | | 200 · 404 · 409 |
| 17 | `GET /resumen` | Ventas: total, pedidos y unidades por producto | | 200 |
| 18 | `GET /` | Índice con la lista de servicios | | 200 |

Significado de los códigos: **400** = datos inválidos, **404** = no existe, **409** = choca con el estado actual (sin stock, correo repetido, carrito vacío, pedido ya cancelado). Todo error llega como `{"error": "mensaje"}`.

Ejemplo de respuesta de `POST /pedidos`:

```json
{
  "id": 1,
  "clienteId": 2,
  "cliente": "Luis Paz",
  "lineas": [
    { "nombre": "Mouse inalambrico", "precio": 12.5, "cantidad": 2, "subtotal": 25 }
  ],
  "envio": { "codigo": "express", "nombre": "Express", "costo": 6, "diasEntrega": 1 },
  "subtotal": 25,
  "total": 31,
  "estado": "confirmado"
}
```

### ¿Por qué estos servicios?

Cada servicio corresponde a una de las 13 funcionalidades planificadas en el AA1. Así el sistema web hace lo mismo que el menú de consola, ni más ni menos. Se agregaron cuatro servicios más:
- `GET /clientes/{id}` y `GET /pedidos/{id}`, porque una API necesita consultar un recurso individual.
- `GET /envios`, para mostrar la interfaz `MetodoEnvio` en acción: el mismo subtotal da un costo distinto según el método.
- `GET /resumen`, que reúne las cifras de ventas en una sola lectura.

No se expusieron funciones internas como `Pedido.cancelar()`, para que ninguna solicitud pueda dejar el stock incoherente.

## Estructura

```
EcommerceGo/                     módulo: ecommercego
├── main.go                      arranque: servidor web o menú (-consola)
├── consola.go                   menú de consola (usa la misma Tienda)
├── api/api.go                   18 servicios web (net/http)
├── api/json.go                  lectura y escritura de JSON, errores → códigos HTTP, registro
├── tienda/tienda.go             struct Tienda con sync.Mutex (estado compartido)
├── tienda/vistas.go             copias con etiquetas json para responder
├── productos/                   struct Producto y Catalogo
├── clientes/                    struct Cliente y Registro
├── carrito/                     struct Item y Carrito
├── pedidos/                     Pedido, Linea, Gestor e interfaz MetodoEnvio
├── entrada/                     lectura del teclado (menú)
├── cmd/simulador/               compras simultáneas con goroutines
├── demo.http                    demostración de todos los servicios (REST Client)
├── *_test.go                    pruebas unitarias, de servicios, aceptación y concurrencia
└── docs/                        AA1, informe final (ECD_Informe_TiendaGo.pdf) y diagrama de clases
```

## Integración de las 4 unidades

| Unidad | Tema | Dónde se ve en el proyecto |
|---|---|---|
| 1 | Fundamentos, funciones y paquetes | 7 paquetes con responsabilidades separadas; funciones con varios retornos `(valor, error)`; maps y slices |
| 2 | Structs, métodos y encapsulación | `Producto`, `Cliente`, `Carrito`, `Pedido`, `Tienda`; campos privados con getters y setters que validan; receptores de valor y de puntero |
| 3 | Errores e interfaces | Errores base con `errors.Is` y `%w`, traducidos a 400/404/409; interfaz `MetodoEnvio` con 3 implementaciones; `fmt.Stringer` |
| 4 | Concurrencia y servicios web | `net/http` y `encoding/json`; `sync.Mutex` en `Tienda`; goroutines, `WaitGroup` y canales en el simulador y las pruebas; `go test -race` limpio |

## Diagrama de clases

![Diagrama de clases](docs/diagrama_clases.png)

## Decisiones técnicas

1. **Un paquete por responsabilidad.** `api` solo traduce HTTP ↔ JSON, `tienda` coordina y protege el estado, y los paquetes del AA2 (`productos`, `clientes`, `carrito`, `pedidos`) guardan las reglas del negocio. Así el menú de consola y la web usan la misma lógica, y las reglas se prueban sin servidor.
2. **Un solo `sync.Mutex` en `Tienda`.** Todas las operaciones públicas toman el candado y lo sueltan con `defer`. Se descartó un candado por producto: una compra toca varios productos, el carrito y el historial a la vez, y con varios candados habría riesgo de *deadlock* si dos compras los toman en distinto orden. Para una tienda pequeña, un candado es simple y suficientemente rápido (cada operación dura microsegundos).
3. **Revisar y descontar el stock dentro del mismo `Lock`.** Es la sección crítica: si otra compra pudiera colarse entre "hay stock" y "descontar", se venderían unidades que no existen.
4. **Vistas en lugar de punteros.** `Tienda` devuelve copias (`ProductoVista`, `PedidoVista`...) y nunca el `*Producto` interno, para que nadie lea o modifique datos fuera del candado. Además, `encoding/json` solo ve campos exportados: las vistas tienen campos en mayúscula y etiquetas `json:"..."`, y las entidades conservan su encapsulación.
5. **Errores con nombre traducidos a HTTP.** Las reglas devuelven errores base (`ErrSinStock`, `ErrNoExiste`...) y `codigoHTTP` los convierte con `errors.Is`. Las reglas no saben nada de HTTP.
6. **La interfaz `MetodoEnvio` se mantiene.** El JSON trae un código (`"express"`) y `BuscarMetodo` lo convierte en la implementación. Para agregar un envío nuevo basta con un struct más y una línea en el map.
7. **Validación estricta del JSON.** `DisallowUnknownFields` rechaza campos mal escritos (`"precioo"`), que si no se ignorarían en silencio. `MaxBytesReader` limita el cuerpo a 1 MB, y el servidor tiene tiempos límite.
8. **Sin paquetes de terceros.** Solo la biblioteca estándar: `net/http`, `encoding/json`, `sync`, `errors`, `fmt`, `strconv`, `strings`, `sort`, `math`, `time`, `flag`, `log`, `bufio`, `os` y `testing`.

## Pruebas

Comando: `go test -race ./...` → 21 pruebas, todas correctas y sin carreras de datos.

| Tipo | Archivo | Qué comprueba |
|---|---|---|
| Unitarias | `productos/productos_test.go`, `pedidos/pedidos_test.go` | Validaciones de los constructores y setters, stock, polimorfismo del envío, confirmar en dos pasadas |
| Unitarias de la tienda | `tienda/tienda_test.go` | Flujo de compra, cancelar devuelve el stock, las vistas son copias, 9 errores de reglas con `errors.Is` |
| De servicios | `api/api_test.go` (`TestServicios`) | 38 solicitudes con `httptest`: cada servicio con su código esperado, casos buenos y malos, el formato `{"error"}` y las listas vacías como `[]` |
| De aceptación | `api/api_test.go` | 1) un cliente se registra, compra y consulta su pedido; 2) el pedido conserva el precio histórico; 3) cancelar libera el stock para otro cliente |
| De concurrencia | `tienda/tienda_test.go`, `api/api_test.go` | 50 compradores confirman a la vez con stock 10 (se venden exactamente 10); 30 solicitudes HTTP simultáneas con stock 5; 300 lecturas y escrituras mezcladas sin perder registros |

Cobertura: `api` 84 %, `tienda` 77 %.

Demostración en vivo: con `go run .` y `go run ./cmd/simulador`, 20 compradores confirman a la vez el teclado (stock 5): **5 ventas, 15 respuestas 409, stock final 0**.

## Errores encontrados y cómo se corrigieron

| Error | Cómo se detectó | Corrección |
|---|---|---|
| Sin el `Mutex` se venden unidades de más | Experimento: se quitó el `Lock` de `ConfirmarPedido` a propósito. La prueba vendió **11 monitores con stock 10** y `go test -race` mostró `WARNING: DATA RACE` | Revisar y descontar el stock dentro del mismo `Lock` (el candado se volvió a poner) |
| Un producto eliminado seguía en los carritos y se podía comprar | Revisando el flujo "eliminar producto y luego confirmar" | `EliminarProducto` también lo quita de todos los carritos; lo comprueba `TestEliminarProductoLoQuitaDeLosCarritos` |
| La primera prueba de concurrencia fallaba con "carrito vacío" | Al llegar el stock a 0, los compradores ya no podían ni agregar al carrito, y la prueba no medía la carrera de la confirmación | Se separó la preparación (llenar los carritos) de la carrera: un canal hace de "línea de salida" y todos confirman a la vez |
| `go vet` marcó "using resp before checking for errors" en una prueba | `go vet ./...` | Revisar el error de `http.Get` antes de usar la respuesta |

Riesgos previstos al diseñar (cubiertos por las pruebas):
- `encoding/json` no ve campos privados, así que un `*Producto` saldría como `{}`. Por eso existen las vistas.
- Un slice nil se convierte en `null`. Las listas se inician con `[]T{}`, y `TestListasVaciasSonArreglos` lo comprueba.
- Un campo mal escrito (`"precioo"`) se ignoraría en silencio. `DisallowUnknownFields` responde 400.
- Con `float64`, `0.1 + 0.2` da `0.30000000000000004`. Las vistas redondean a 2 decimales.

## Limitaciones

- **Los datos viven en memoria**: al apagar el servidor se pierden. El siguiente paso sería una base de datos (por ejemplo, SQLite o PostgreSQL) detrás de la misma `Tienda`.
- **Un solo candado** pone en fila todas las operaciones. Con miles de usuarios convendría `sync.RWMutex` (lecturas en paralelo) o candados por producto con un orden fijo.
- **Sin autenticación**: cualquiera puede cambiar precios o cancelar pedidos. Haría falta login, roles (administrador o cliente) y HTTPS.
- **El carrito no reserva stock**: dos clientes pueden tener el último producto en su carrito, y solo el primero que confirma lo compra (el otro recibe 409).
- **Los montos usan `float64`.** En un sistema real se usarían centavos enteros para evitar errores de redondeo.
- **La validación del correo es simple** (revisa la `@` y el punto, sin espacios).

## Entregas anteriores

- AA1 · Planeación (funciones y paquetes): `docs/AA1_Planeacion_TiendaGo.pdf`
- AA2 · Desarrollo con structs, encapsulación, errores e interfaces: commit `7ea3d92`
- Práctica de la semana 1: `practicas/semana01/`
