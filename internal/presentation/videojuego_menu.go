package presentation

import "fmt"

func (a *App) menuVideojuegos() {
	for !a.c.Cerrada() {
		fmt.Println("\n--- VIDEOJUEGOS ---")
		fmt.Println("1. Crear\n2. Listar\n3. Editar\n4. Eliminar\n0. Volver")
		switch a.c.Texto("Opción: ") {
		case "1":
			nombre := a.c.Texto("Nombre: ")
			genero := a.c.Texto("Género: ")
			desc := a.c.Texto("Descripción: ")
			v, err := a.videojuegos.Crear(nombre, genero, desc)
			if err != nil {
				MostrarError(err)
				continue
			}
			fmt.Printf("✔ Videojuego creado con ID %d\n", v.ID())
		case "2":
			lista, err := a.videojuegos.Listar()
			if err != nil {
				MostrarError(err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("No hay videojuegos registrados.")
			}
			for _, v := range lista {
				fmt.Printf("[%d] %s | %s | %s\n", v.ID(), v.Nombre(), v.Genero(), v.Descripcion())
			}
		case "3":
			id := a.c.Entero("ID del videojuego: ")
			nombre := a.c.Texto("Nuevo nombre: ")
			genero := a.c.Texto("Nuevo género: ")
			desc := a.c.Texto("Nueva descripción: ")
			if err := a.videojuegos.Actualizar(id, nombre, genero, desc); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Videojuego actualizado.")
		case "4":
			id := a.c.Entero("ID del videojuego: ")
			if err := a.videojuegos.Eliminar(id); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Videojuego eliminado.")
		case "0":
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida.")
			}
		}
	}
}
