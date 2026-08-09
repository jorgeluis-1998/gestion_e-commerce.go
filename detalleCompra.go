// =================================================================
// ==========================DETALLE DE COMPRA==================================
// ==================================================================
// creamos unas clase que se llame detalle de compra donde se detalla todo
package models

type DetalleCompra struct {
	producto *Producto
	cantidad int
	subtotal float64
}

// encapsulamos cada item
// creamos los metodos get y set para producto

func (d *DetalleCompra) GetProducto() *Producto {
	return d.producto
}

func (d *DetalleCompra) SetProducto(p *Producto) {
	d.producto = p
	if p != nil {
		d.subtotal = float64(d.cantidad) * p.GetPrecio()
	}
}

// usamos los metodo sget y set para Cantidad

func (d *DetalleCompra) GetCantidad() int {
	return d.cantidad
}

func (d *DetalleCompra) SetCantidad(cant int) {
	d.cantidad = cant
	if d.producto != nil {
		d.subtotal = float64(cant) * d.producto.GetPrecio()
	}
}

func (d *DetalleCompra) GetSubtotal() float64 {
	return d.subtotal
}
