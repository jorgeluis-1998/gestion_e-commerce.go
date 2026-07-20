# gestion_e-commerce.go
Sistema de gestion de e-commerce, programado en GO
package main

import (
	"fmt"
	"log"

	"gestion-ecommerce/domain"
	"gestion-ecommerce/fp"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
