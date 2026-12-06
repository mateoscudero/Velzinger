package presentation

import "fmt"

func (a *App) menuTransmisiones() {
	for !a.c.Cerrada() {
		fmt.Println("\n--- TRANSMISIONES ---")
		fmt.Println("1. Programar\n2. Listar\n3. Cambiar estado\n4. Eliminar\n0. Volver")
		switch a.c.Texto("Opción: ") {
		case "1":
			idCanal := a.c.Entero("ID del canal: ")
			idJuego := a.c.Entero("ID del videojuego: ")
			titulo := a.c.Texto("Título: ")
			fecha := a.c.Texto("Fecha (AAAA-MM-DD): ")
			t, err := a.transmisiones.Programar(idCanal, idJuego, titulo, fecha)
			if err != nil {
				MostrarError(err)
				continue
			}
			fmt.Printf("✔ Transmisión programada con ID %d\n", t.ID())
		case "2":
			lista, err := a.transmisiones.Listar()
			if err != nil {
				MostrarError(err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("No hay transmisiones registradas.")
			}
			for _, t := range lista {
				fmt.Printf("[%d] %s | canal %d | juego %d | %s | %s\n",
					t.ID(), t.Titulo(), t.IDCanal(), t.IDVideojuego(), t.Estado(), t.Fecha())
			}
		case "3":
			id := a.c.Entero("ID de la transmisión: ")
			estado := a.c.Texto("Nuevo estado (programada / en_vivo / finalizada): ")
			if err := a.transmisiones.CambiarEstado(id, estado); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Estado actualizado.")
		case "4":
			id := a.c.Entero("ID de la transmisión: ")
			if err := a.transmisiones.Eliminar(id); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Transmisión eliminada.")
		case "0":
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida.")
			}
		}
	}
}
