package main

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Contoh: DATABASE_DSN="host=localhost user=postgres password=... dbname=belajar_gorm port=5432 sslmode=disable"
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		panic("DATABASE_DSN belum diatur")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	fmt.Println("Database Berhasil terhubung")

	_ = db
}
