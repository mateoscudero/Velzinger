package presentation

import "fmt"

func (a *App) menuCanales() {
	for !a.c.Cerrada() {
		fmt.Println("\n--- CANALES ---")
		fmt.Println("1. Crear\n2. Listar\n3. Editar\n4. Cambiar estado\n5. Eliminar\n0. Volver")
		switch a.c.Texto("Opción: ") {
		case "1":
			idUsuario := a.c.Entero("ID del usuario dueño: ")
			nombre := a.c.Texto("Nombre del canal: ")
			desc := a.c.Texto("Descripción: ")
			c, err := a.canales.Crear(idUsuario, nombre, desc)
			if err != nil {
				MostrarError(err)
				continue
			}
			fmt.Printf("✔ Canal creado con ID %d\n", c.ID())
		case "2":
			lista, err := a.canales.Listar()
			if err != nil {
				MostrarError(err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("No hay canales registrados.")
			}
			for _, c := range lista {
				fmt.Printf("[%d] %s (dueño: usuario %d) - %s - %s\n", c.ID(), c.Nombre(), c.IDUsuario(), c.Estado(), c.Descripcion())
			}
		case "3":
			id := a.c.Entero("ID del canal: ")
			nombre := a.c.Texto("Nuevo nombre: ")
			desc := a.c.Texto("Nueva descripción: ")
			if err := a.canales.Actualizar(id, nombre, desc); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Canal actualizado.")
		case "4":
			id := a.c.Entero("ID del canal: ")
			estado := a.c.Texto("Nuevo estado (activo / suspendido): ")
			if err := a.canales.CambiarEstado(id, estado); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Estado actualizado.")
		case "5":
			id := a.c.Entero("ID del canal: ")
			if err := a.canales.Eliminar(id); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Canal eliminado.")
		case "0":
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida.")
			}
		}
	}
}
