package main

import (
	"fmt"
	"os"

	"velzinger/internal/application"
	"velzinger/internal/infrastructure/database"
	"velzinger/internal/presentation"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer db.Close()

	fmt.Println("====================================")
	fmt.Println("     BIENVENIDO A VELZINGER")
	fmt.Println(" Sistema de Gestión de Streaming")
	fmt.Println("====================================")

	// Repositorios (infraestructura)
	usuarioRepo := database.NuevoUsuarioRepo(db)
	videojuegoRepo := database.NuevoVideojuegoRepo(db)
	canalRepo := database.NuevoCanalRepo(db)
	transmisionRepo := database.NuevoTransmisionRepo(db)
	seguimientoRepo := database.NuevoSeguimientoRepo(db)

	// Servicios (aplicación): reciben los repositorios a través de interfaces
	usuarios := application.NuevoUsuarioService(usuarioRepo)
	videojuegos := application.NuevoVideojuegoService(videojuegoRepo)
	canales := application.NuevoCanalService(canalRepo, usuarioRepo)
	transmisiones := application.NuevoTransmisionService(transmisionRepo, canalRepo, videojuegoRepo)
	seguimientos := application.NuevoSeguimientoService(seguimientoRepo, usuarioRepo, canalRepo)

	// Presentación
	app := presentation.NuevaApp(os.Stdin, usuarios, videojuegos, canales, transmisiones, seguimientos)
	app.Ejecutar()
}
