// =================================================================
// ==========================PRODUCTO==================================
// ==================================================================
// creacion de una nueva clase llamada producto
package models

type Producto struct {
	id          int
	nombre      string
	descripcion string
	precio      float64
	stock       int
}

// creacion de get y set para el campo id

func (p *Producto) GetId() int {
	return p.id
}

func (p *Producto) SetId(id int) {
	p.id = id
}

// creacion de get y set para el campo nombre

func (p *Producto) GetNombre() string {
	return p.nombre
}

func (p *Producto) SetNombre(nombre string) {
	p.nombre = nombre
}

// creacion de get y set paa el campo descripcion

func (p *Producto) GetDescripcion() string {
	return p.descripcion
}

func (p *Producto) SetDescripcion(desccrpcion string) {
	p.descripcion = desccrpcion
}

// creacion de get y set para el campo precio

func (p *Producto) GetPrecio() float64 {
	return p.precio
}

func (p *Producto) SetPrecio(precio float64) {
	p.precio = precio
}

// creacion de get y set para el campo stock

func (p *Producto) GetStock() int {
	return p.stock
}

func (p *Producto) SetStock(stock int) {
	p.stock = stock
}
