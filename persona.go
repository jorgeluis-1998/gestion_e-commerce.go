// =================================================================
// ==========================PERSONA==================================
// ==================================================================
// creacion de la clase persona
package models

type Persona struct {
	id         int
	nombre     string
	email      string
	contraseña string
	telefono   int
}

// creamos el encapsulamiento usando get y set
// creacion del get
func (p *Persona) GetId() int {
	return p.id
}

// creacion del set
func (p *Persona) SetId(id int) {
	p.id = id
}

// atributos get y set para el campo nombre
func (p *Persona) GetNombre() string {
	return p.nombre
}

func (p *Persona) SetNombre(nombre string) {
	p.nombre = nombre
}

// atributos get y set para el campo email

func (p *Persona) GetEmail() string {
	return p.email
}

func (p *Persona) SetEmail(email string) {
	p.email = email
}

// creacion de atributos  get y set para el campo contraseña

func (p *Persona) GetContraseña() string {
	return p.contraseña
}

func (p *Persona) SetContraseña(contraseña string) {
	p.contraseña = contraseña
}

// creaion de atributos get y set para el campo telefono

func (p *Persona) GetTelefono() int {
	return p.telefono
}

func (p *Persona) SetTelefono(telefono int) {
	p.telefono = telefono
}
