/*
Proyeto: Sistema de E-Commerce
Autor: Jorge Luis Aguas
clase: Programacion orientada a objetos
Descripcion: este es el punto de entrada principal a la aplicacion
este archivo se encarga de verificar la conexion a la base de datos MySql
y se ejecuta la prueba de hacer pedidos
se levanta el servidor HTTP
*/

package main

import (
	"bufio" // captura la entrada de texto por consola
	"fmt"   // funcion para imprimir
	"log"   // registra los errores y los eventos del sistema
	"net/http"
	"os"      // accede a la entrada estandar del teclado
	"strconv" // Convierte cadenas de texto a numeros
	"strings" // Limpia espacios y saltos de linea
	"time"    // maneja las fechas y el tiempo de los pedidos

	"proyecto/db"
	"proyecto/models"
)

// validamos que la bace de datos este enlasada
func main() {
	db, err := db.Connect()

	//validamos la conexion
	if err != nil {
		log.Fatalf("Error al conectra con la base de datos: %v", err)
	}

	//vamos a usar una funcion defer para la finalizacion del programa
	defer db.Close()

	reader := bufio.NewReader(os.Stdin)

	// vamos a hacer una prueba para crear un pedido de ecommerce
	// =========================================================
	// INGRESO DE DATOS POR CONSOLA PARA CREAR EL PEDIDO
	// =========================================================
	fmt.Println("\n==========================================")
	fmt.Println("      CREACIÓN INTERACTIVA DE PEDIDO      ")
	fmt.Println("==========================================")

	// 1. Pedimos los datos del Usuario
	usuario := &models.Usuario{}
	usuario.SetId(1)

	fmt.Print("Ingrese el Nombre del cliente: ")
	nombre, _ := reader.ReadString('\n')
	usuario.SetNombre(strings.TrimSpace(nombre))

	fmt.Print("Ingrese el Email: ")
	email, _ := reader.ReadString('\n')
	usuario.SetEmail(strings.TrimSpace(email))

	fmt.Print("Ingrese la Dirección de Envío: ")
	direccion, _ := reader.ReadString('\n')
	usuario.SetDireccionEnvio(strings.TrimSpace(direccion))

	// 2. Pedimos los datos del Producto
	fmt.Println("\n--- Datos del Producto ---")
	prod := &models.Producto{}
	prod.SetId(101)

	fmt.Print("Nombre del producto: ")
	nomProd, _ := reader.ReadString('\n')
	prod.SetNombre(strings.TrimSpace(nomProd))

	fmt.Print("Precio del producto ($): ")
	precioStr, _ := reader.ReadString('\n')
	precio, _ := strconv.ParseFloat(strings.TrimSpace(precioStr), 64)
	prod.SetPrecio(precio)

	fmt.Print("Cantidad a comprar: ")
	cantStr, _ := reader.ReadString('\n')
	cant, _ := strconv.Atoi(strings.TrimSpace(cantStr))

	// 3. En esta parte se arma el Detalle y Carrito
	detalle := &models.DetalleCompra{}
	detalle.SetCantidad(cant)
	detalle.SetProducto(prod)

	carrito := &models.CarritoCompras{}
	carrito.SetId(1)
	carrito.SetUsuario(usuario)
	carrito.AgregarDetalle(detalle)

	// aqui se calcula el total acumulado
	var totalPedido float64
	for _, det := range carrito.GetDetalles() {
		totalPedido += det.GetSubtotal()
	}

	// 4. Creamos el Pago con los datos generados
	pago := &models.Pago{}
	pago.SetId(1)
	pago.SetMonto(totalPedido)
	pago.SetFechaPago(time.Now())
	pago.SetIdTransaccion("TRX-" + strconv.FormatInt(time.Now().Unix(), 10))

	// 5. Creamos el Pedido
	pedido := &models.Pedido{}
	pedido.SetId(0001)
	pedido.SetFecha(time.Now())
	pedido.SetTotal(totalPedido)
	pedido.SetEstadoPedido("PAGADO")
	pedido.SetPago(pago)
	pedido.SetCarrito(carrito)

	// 6. Imprimimos el  comprobante en de la compra en la terminal
	fmt.Println("\n==========================================")
	fmt.Printf(" RESUMEN DEL PEDIDO #%d GENERADO\n", pedido.GetId())
	fmt.Println("==========================================")
	fmt.Printf("Cliente: %s | Email: %s\n", pedido.GetCarrito().GetUsuario().GetNombre(), pedido.GetCarrito().GetUsuario().GetEmail())
	fmt.Printf("Dirección: %s\n", pedido.GetCarrito().GetUsuario().GetDireccionEnvio())
	fmt.Println("--- Detalle de la compra ---")
	for i, det := range pedido.GetCarrito().GetDetalles() {
		fmt.Printf("%d. %s x%d u. | Subtotal: $%.2f\n", i+1, det.GetProducto().GetNombre(), det.GetCantidad(), det.GetSubtotal())
	}
	fmt.Printf("TOTAL A PAGAR: $%.2f\n", pedido.GetTotal())
	fmt.Printf("Estado: %s\n", pedido.GetEstadoPedido())
	fmt.Printf("Transacción ID: %s\n", pedido.GetPago().GetIdTransaccion())
	fmt.Println("==========================================\n")

	// levantando un servidor
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
