package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func Connect() (*sql.DB, error) {

	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	// leer y configurar los parametros de coneccion con la base de datos
	dns := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// CREACION CON LA BD
	db, err := sql.Open("mysql", dns)
	if err != nil {
		return nil, err
	}

	// probar la conexion
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Conexion exitosa a la BD")
	return db, nil
}
