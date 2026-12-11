package main

import (
	"fmt"
	"net/http"
	"os"

	"velzinger/internal/application"
	"velzinger/internal/infrastructure/database"
	"velzinger/internal/presentation"
	"velzinger/internal/presentation/api"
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

	// Servicios (aplicación)
	usuarios := application.NuevoUsuarioService(usuarioRepo)
	videojuegos := application.NuevoVideojuegoService(videojuegoRepo)
	canales := application.NuevoCanalService(canalRepo, usuarioRepo)
	transmisiones := application.NuevoTransmisionService(transmisionRepo, canalRepo, videojuegoRepo)
	seguimientos := application.NuevoSeguimientoService(seguimientoRepo, usuarioRepo, canalRepo)

	// Si escribes "consola" al ejecutar, se abre el menú de antes.
	if len(os.Args) > 1 && os.Args[1] == "consola" {
		app := presentation.NuevaApp(os.Stdin, usuarios, videojuegos, canales, transmisiones, seguimientos)
		app.Ejecutar()
		return
	}

	// Si no, se enciende el servidor de servicios web.
	servidor := api.Nueva(usuarios, videojuegos, canales, transmisiones, seguimientos)
	fmt.Println("Servidor VELZINGER activo. Abre en el navegador:")
	fmt.Println("  Inicio:        http://localhost:8080")
	fmt.Println("  Usuarios:      http://localhost:8080/usuarios")
	fmt.Println("  Videojuegos:   http://localhost:8080/videojuegos")
	fmt.Println("  Canales:       http://localhost:8080/canales")
	fmt.Println("  Transmisiones: http://localhost:8080/transmisiones")
	fmt.Println("  Seguimientos: http://localhost:8080/seguimientos")
	if err := http.ListenAndServe(":8080", servidor.Rutas()); err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
