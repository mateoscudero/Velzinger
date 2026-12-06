package presentation

import (
	"fmt"
	"io"

	"velzinger/internal/application"
)

// App agrupa la consola y todos los servicios que usan los menús.
type App struct {
	c             *Consola
	usuarios      *application.UsuarioService
	videojuegos   *application.VideojuegoService
	canales       *application.CanalService
	transmisiones *application.TransmisionService
	seguimientos  *application.SeguimientoService
}

func NuevaApp(entrada io.Reader,
	u *application.UsuarioService,
	v *application.VideojuegoService,
	c *application.CanalService,
	t *application.TransmisionService,
	s *application.SeguimientoService) *App {
	return &App{c: NuevaConsola(entrada), usuarios: u, videojuegos: v, canales: c, transmisiones: t, seguimientos: s}
}

func MostrarMenu() {
	fmt.Println("\n====================================")
	fmt.Println("       VELZINGER STREAMING")
	fmt.Println("====================================")
	fmt.Println("1. Gestión de usuarios")
	fmt.Println("2. Gestión de videojuegos")
	fmt.Println("3. Gestión de canales")
	fmt.Println("4. Gestión de transmisiones")
	fmt.Println("5. Gestión de seguimientos")
	fmt.Println("0. Salir")
	fmt.Println("====================================")
}

// Ejecutar es el bucle del menú principal.
func (a *App) Ejecutar() {
	for !a.c.Cerrada() {
		MostrarMenu()
		switch a.c.Texto("Seleccione una opción: ") {
		case "1":
			a.menuUsuarios()
		case "2":
			a.menuVideojuegos()
		case "3":
			a.menuCanales()
		case "4":
			a.menuTransmisiones()
		case "5":
			a.menuSeguimientos()
		case "0":
			fmt.Println("Gracias por utilizar VELZINGER.")
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida. Intente nuevamente.")
			}
		}
	}
}
