// =================================================================
// ==========================CARRITO DE COMPRAS==================================
// ==================================================================
// creamo unas clase que se llame CarritoCompras
package models

type CarritoCompras struct {
	id       int
	detalles []*DetalleCompra // aqui se pondria los producto elegidos
	usuario  *Usuario         // de quien es el carrito de compras
}

// usamos los metodos get y set para el id

func (c *CarritoCompras) GetId() int {
	return c.id
}

func (c *CarritoCompras) SetId(id int) {
	c.id = id
}

func (c *CarritoCompras) AgregarDetalle(d *DetalleCompra) {
	c.detalles = append(c.detalles, d)
}

// usamos los metodos get y set para detalles y usuario

func (c *CarritoCompras) GetDetalles() []*DetalleCompra {
	return c.detalles
}

func (c *CarritoCompras) GetUsuario() *Usuario {
	return c.usuario
}

func (c *CarritoCompras) SetUsuario(u *Usuario) {
	c.usuario = u
}
