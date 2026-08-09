// =================================================================
// ==========================USUARIO==================================
// ==================================================================
// creacion de una nueva clase que se llame suario

package models

import (
	"log"
	"proyecto/db"
)

type Usuario struct {
	Persona
	direccionEnvio string
}

// usamos los metodos get y set para el modulo direccionEnvio

func (u *Usuario) GetDireccionEnvio() string {
	return u.direccionEnvio
}

func (u *Usuario) SetDireccionEnvio(direccionEnvio string) {
	u.direccionEnvio = direccionEnvio
}

//=================================================================
// =========================ADMINISTRADOR==========================
//=================================================================
// creacion de una nueva clase llamada administrador
// que va a tener la clase persona que ahi esta toda la herencia que necesita

type Administrador struct {
	Persona
}

//REALIZAMOS EL CRUD DE LA TABLA USUARIO
// CrearUsuario inserta los datos de un cliente directamente en la BD

func CrearUsuario(nombre, email, contrasena, direccion string, telefono int) error {
	// 1. Conectamos con la Base de Datos
	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return err
	}
	// 2. usamos la funcion defer para cerrar la conexión al finalizar la ejecución
	defer DB.Close()

	// 3. Preparamos la sentencia SQL que permita insertar un registro en la tabla usuario
	sentenciaSql, err := DB.Prepare("INSERT INTO usuarios(nombre, email, contrasena, direccion_envio, telefono) VALUES(?, ?, ?, ?, ?)")
	if err != nil {
		log.Println("Error al preparar la consulta SQL:", err)
		return err
	}

	// 4. Cerramos la conexion con defer
	defer sentenciaSql.Close()

	// 5. ejecutamos la consulta
	_, err = sentenciaSql.Exec(nombre, email, contrasena, direccion, telefono)
	if err != nil {
		log.Println("Error al guardar el usuario:", err)
		return err
	}

	log.Println("Usuario registrado con éxito en la Base de Datos")
	return nil
}
