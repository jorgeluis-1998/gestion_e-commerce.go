// =================================================================
// ==========================PEDIDO==================================
// ==================================================================
// creamos una nueva clase llamada Pedido
package models

import "time"

type Pedido struct {
	id           int
	fecha        time.Time
	total        float64
	estadoPedido string
	pago         *Pago
	carrito      *CarritoCompras
}

// creamos las funciones get y set para cada campo
// creacion de funciones get y set para el campo id

func (p *Pedido) GetId() int {
	return p.id
}

func (p *Pedido) SetId(id int) {
	p.id = id
}

// creacion de funciones get y set para el campo fecha

func (p *Pedido) GetFecha() time.Time {
	return p.fecha
}

func (p *Pedido) SetFecha(f time.Time) {
	p.fecha = f
}

//  creacion de funciones get y set para el campo total

func (p *Pedido) GetTotal() float64 {
	return p.total
}

func (p *Pedido) SetTotal(t float64) {
	p.total = t
}

// creacion de funciones get y set para el campo estadopedido

func (p *Pedido) GetEstadoPedido() string {
	return p.estadoPedido
}

func (p *Pedido) SetEstadoPedido(e string) {
	p.estadoPedido = e
}

// creacion de funciones get y set para el campo pago

func (p *Pedido) GetPago() *Pago {
	return p.pago
}

func (p *Pedido) SetPago(pago *Pago) {
	p.pago = pago
}

// creacion de funciones get y set para el campo carrito

func (p *Pedido) GetCarrito() *CarritoCompras {
	return p.carrito
}

func (p *Pedido) SetCarrito(c *CarritoCompras) {
	p.carrito = c
}
