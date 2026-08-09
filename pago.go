// =================================================================
// ==========================PAGO==================================
// ==================================================================
// creacion de una nueva clase llamda pago donde se efectuara detalladamente todo

package models

import "time"

type Pago struct {
	id            int
	monto         float64
	fechaPago     time.Time
	idTransaccion string
}

// creamos los atributos para cada campo
// atributos get y set para el campo id

func (p *Pago) GetId() int {
	return p.id
}

func (p *Pago) SetId(id int) {
	p.id = id
}

// ccramos los atrubitos para el campo monto

func (p *Pago) GetMonto() float64 {
	return p.monto
}

func (p *Pago) SetMonto(monto float64) {
	p.monto = monto
}

// creamos los atributos para el campo fecha pago

func (p *Pago) GetFechaPago() time.Time {
	return p.fechaPago
}

func (p *Pago) SetFechaPago(f time.Time) {
	p.fechaPago = f
}

// creamos los atributos para el campo idtransaccion

func (p *Pago) GetIdTransaccion() string {
	return p.idTransaccion
}

func (p *Pago) SetIdTransaccion(id string) {
	p.idTransaccion = id
}
