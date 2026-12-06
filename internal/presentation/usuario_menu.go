package presentation

import "fmt"

func (a *App) menuUsuarios() {
	for !a.c.Cerrada() {
		fmt.Println("\n--- USUARIOS ---")
		fmt.Println("1. Registrar\n2. Listar\n3. Editar\n4. Eliminar\n0. Volver")
		switch a.c.Texto("Opción: ") {
		case "1":
			nombre := a.c.Texto("Nombre: ")
			correo := a.c.Texto("Correo: ")
			pass := a.c.Texto("Contraseña (mín. 6 caracteres): ")
			u, err := a.usuarios.Registrar(nombre, correo, pass)
			if err != nil {
				MostrarError(err)
				continue
			}
			fmt.Printf("✔ Usuario registrado con ID %d\n", u.ID())
		case "2":
			lista, err := a.usuarios.Listar()
			if err != nil {
				MostrarError(err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("No hay usuarios registrados.")
			}
			for _, u := range lista {
				fmt.Printf("[%d] %s - %s (%s)\n", u.ID(), u.Nombre(), u.Correo(), u.Rol())
			}
		case "3":
			id := a.c.Entero("ID del usuario: ")
			nombre := a.c.Texto("Nuevo nombre: ")
			correo := a.c.Texto("Nuevo correo: ")
			if err := a.usuarios.Actualizar(id, nombre, correo); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Usuario actualizado.")
		case "4":
			id := a.c.Entero("ID del usuario: ")
			if err := a.usuarios.Eliminar(id); err != nil {
				MostrarError(err)
				continue
			}
			fmt.Println("✔ Usuario eliminado.")
		case "0":
			return
		default:
			if !a.c.Cerrada() {
				fmt.Println("Opción no válida.")
			}
		}
	}
}
