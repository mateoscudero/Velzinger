package presentation

import "fmt"

func (a *App) menuSeguimientos() {
	for !a.c.Cerrada() {
		fmt.Println("\n--- SEGUIMIENTOS ---")
		fmt.Println("1. Seguir un canal\n2. Ver canales que sigue un usuario\n3. Dejar de seguir\n0. Volver")
		switch a.c.Texto("Opción: ") {
		case "1":
			idUsuario := a.c.Entero("ID del usuario: ")
			idCanal := a.c.Entero("ID del canal: ")
			if err := a.seguimientos.Seguir(idUsuario, idCanal); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Ahora sigue el canal.")
		case "2":
			idUsuario := a.c.Entero("ID del usuario: ")
			lista, err := a.seguimientos.ListarPorUsuario(idUsuario)
			if err != nil {
				MostrarError(err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("Ese usuario no sigue ningún canal.")
			}
			for _, s := range lista {
				fmt.Printf("[%d] canal %d (desde %s)\n", s.ID(), s.IDCanal(), s.Fecha())
			}
		case "3":
			idUsuario := a.c.Entero("ID del usuario: ")
			idCanal := a.c.Entero("ID del canal: ")
			if err := a.seguimientos.DejarDeSeguir(idUsuario, idCanal); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Dejó de seguir el canal.")
		case "0":
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida.")
			}
		}
	}
}
