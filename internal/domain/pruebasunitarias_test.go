package domain

import (
	"errors"
	"testing"
	"time"
)

// ==========================================
// PRUEBAS DE USUARIO
// ==========================================

func TestUsuario(t *testing.T) {
	t.Run("Crear usuarios válidos", func(t *testing.T) {
		casos := []struct {
			nombre string
			correo string
			rol    string
		}{
			{"Carlos", "carlos@gmail.com", RolUsuario},
			{"Ana", "ana@hotmail.com", RolAdmin},
			{"Pedro", "pedro@yahoo.com", RolUsuario},
		}

		for _, c := range casos {
			u, err := NuevoUsuario(c.nombre, c.correo, "hash123", c.rol)
			if err != nil {
				t.Errorf("%s: error inesperado: %v", c.nombre, err)
				continue
			}

			if u.Nombre() != c.nombre || u.Correo() != c.correo || u.Rol() != c.rol {
				t.Errorf("Datos incorrectos para %s", c.nombre)
			}
		}
	})

	t.Run("Rechazar datos inválidos", func(t *testing.T) {
		casos := []struct {
			nombre   string
			usuario  string
			correo   string
			rol      string
			esperado error
		}{
			{"Nombre vacío", " ", "ana@gmail.com", RolUsuario, ErrNombreVacio},
			{"Correo inválido", "Ana", "anagmail.com", RolUsuario, ErrCorreoInvalido},
			{"Rol inválido", "Pedro", "pedro@gmail.com", "superadmin", ErrRolInvalido},
		}

		for _, c := range casos {
			_, err := NuevoUsuario(c.usuario, c.correo, "hash123", c.rol)
			if !errors.Is(err, c.esperado) {
				t.Errorf("%s: se esperaba %v, se obtuvo %v", c.nombre, c.esperado, err)
			}
		}
	})

	t.Run("Editar usuario", func(t *testing.T) {
		u, err := NuevoUsuario("Carlos", "carlos@gmail.com", "hash123", RolUsuario)
		if err != nil {
			t.Fatal(err)
		}

		err = u.Editar(" Carlos Actualizado ", " CARLOS@GMAIL.COM ")
		if err != nil {
			t.Fatal(err)
		}

		if u.Nombre() != "Carlos Actualizado" || u.Correo() != "carlos@gmail.com" {
			t.Error("La edición del usuario no produjo los datos esperados")
		}
	})

	t.Run("Cambiar rol", func(t *testing.T) {
		u, err := NuevoUsuario("Carlos", "carlos@gmail.com", "hash123", RolUsuario)
		if err != nil {
			t.Fatal(err)
		}

		if err := u.CambiarRol(RolAdmin); err != nil {
			t.Fatal(err)
		}

		if u.Rol() != RolAdmin {
			t.Error("No se actualizó el rol")
		}
	})
}

// ==========================================
// PRUEBAS DE VIDEOJUEGO
// ==========================================

func TestVideojuego(t *testing.T) {
	t.Run("Crear videojuegos", func(t *testing.T) {
		casos := []struct {
			nombre      string
			genero      string
			descripcion string
		}{
			{"Minecraft", "Sandbox", "Construcción"},
			{"Resident Evil 4", "Terror", "Supervivencia"},
			{"God of War", "Acción", "Aventura"},
		}

		for _, c := range casos {
			v, err := NuevoVideojuego(c.nombre, c.genero, c.descripcion)
			if err != nil {
				t.Errorf("%s: error inesperado: %v", c.nombre, err)
				continue
			}

			if v.Nombre() != c.nombre || v.Genero() != c.genero {
				t.Errorf("Datos incorrectos para %s", c.nombre)
			}
		}
	})

	t.Run("Rechazar nombre vacío", func(t *testing.T) {
		_, err := NuevoVideojuego(" ", "Acción", "Descripción")
		if !errors.Is(err, ErrNombreVacio) {
			t.Errorf("Se esperaba ErrNombreVacio, se obtuvo %v", err)
		}
	})

	t.Run("Editar videojuego", func(t *testing.T) {
		v, err := NuevoVideojuego("Juego anterior", "Acción", "Descripción anterior")
		if err != nil {
			t.Fatal(err)
		}

		err = v.Editar(" Elden Ring ", "RPG", " Mundo abierto ")
		if err != nil {
			t.Fatal(err)
		}

		if v.Nombre() != "Elden Ring" || v.Descripcion() != "Mundo abierto" {
			t.Error("La edición del videojuego no produjo los datos esperados")
		}
	})
}

// ==========================================
// PRUEBAS DE CANAL
// ==========================================

func TestCanal(t *testing.T) {
	t.Run("Crear canal", func(t *testing.T) {
		c, err := NuevoCanal(1, " Canal Gamer ", " Canal de videojuegos ")
		if err != nil {
			t.Fatal(err)
		}

		if c.IDUsuario() != 1 || c.Nombre() != "Canal Gamer" {
			t.Error("Los datos del canal son incorrectos")
		}

		if c.Estado() != CanalActivo || !c.Activo() {
			t.Error("El canal debería estar activo inicialmente")
		}
	})

	t.Run("Rechazar identificador inválido", func(t *testing.T) {
		_, err := NuevoCanal(0, "Canal", "Descripción")
		if !errors.Is(err, ErrIDInvalido) {
			t.Errorf("Se esperaba ErrIDInvalido, se obtuvo %v", err)
		}
	})

	t.Run("Rechazar nombre vacío", func(t *testing.T) {
		_, err := NuevoCanal(1, " ", "Descripción")
		if !errors.Is(err, ErrNombreVacio) {
			t.Errorf("Se esperaba ErrNombreVacio, se obtuvo %v", err)
		}
	})

	t.Run("Editar canal", func(t *testing.T) {
		c, err := NuevoCanal(1, "Canal anterior", "Descripción")
		if err != nil {
			t.Fatal(err)
		}

		err = c.Editar("Canal actualizado", "Nueva descripción")
		if err != nil {
			t.Fatal(err)
		}

		if c.Nombre() != "Canal actualizado" {
			t.Error("No se actualizó el nombre del canal")
		}
	})

	t.Run("Cambiar estado", func(t *testing.T) {
		c, err := NuevoCanal(1, "Canal", "Descripción")
		if err != nil {
			t.Fatal(err)
		}

		err = c.CambiarEstado(CanalSuspendido)
		if err != nil {
			t.Fatal(err)
		}

		if c.Activo() {
			t.Error("El canal suspendido no debería estar activo")
		}

		err = c.CambiarEstado("desconocido")
		if !errors.Is(err, ErrEstadoInvalido) {
			t.Error("Se esperaba ErrEstadoInvalido")
		}
	})
}

// ==========================================
// PRUEBAS DE TRANSMISIÓN
// ==========================================

func TestTransmision(t *testing.T) {
	t.Run("Crear transmisión", func(t *testing.T) {
		tr, err := NuevaTransmision(1, 1, "Directo de videojuegos", "2026-12-15")
		if err != nil {
			t.Fatal(err)
		}

		if tr.Estado() != TransProgramada {
			t.Error("La transmisión debería estar programada")
		}

		if tr.Titulo() != "Directo de videojuegos" {
			t.Error("El título es incorrecto")
		}
	})

	t.Run("Rechazar identificadores inválidos", func(t *testing.T) {
		_, err := NuevaTransmision(0, 1, "Directo", "2026-12-15")
		if !errors.Is(err, ErrIDInvalido) {
			t.Error("Se esperaba ErrIDInvalido")
		}
	})

	t.Run("Rechazar título vacío", func(t *testing.T) {
		_, err := NuevaTransmision(1, 1, " ", "2026-12-15")
		if !errors.Is(err, ErrTituloVacio) {
			t.Error("Se esperaba ErrTituloVacio")
		}
	})

	t.Run("Rechazar fecha inválida", func(t *testing.T) {
		_, err := NuevaTransmision(1, 1, "Directo", "15-12-2026")
		if !errors.Is(err, ErrFechaInvalida) {
			t.Error("Se esperaba ErrFechaInvalida")
		}
	})

	t.Run("Reprogramar transmisión", func(t *testing.T) {
		tr, err := NuevaTransmision(1, 1, "Directo", "2026-12-15")
		if err != nil {
			t.Fatal(err)
		}

		err = tr.Reprogramar("Nuevo directo", "2026-12-20")
		if err != nil {
			t.Fatal(err)
		}

		if tr.Titulo() != "Nuevo directo" || tr.Fecha() != "2026-12-20" {
			t.Error("La transmisión no se reprogramó correctamente")
		}
	})

	t.Run("Cambiar estado", func(t *testing.T) {
		tr, err := NuevaTransmision(1, 1, "Directo", "2026-12-15")
		if err != nil {
			t.Fatal(err)
		}

		err = tr.CambiarEstado(TransEnVivo)
		if err != nil {
			t.Fatal(err)
		}

		if tr.Estado() != TransEnVivo {
			t.Error("El estado de la transmisión no se actualizó")
		}

		err = tr.CambiarEstado("desconocido")
		if !errors.Is(err, ErrEstadoInvalido) {
			t.Error("Se esperaba ErrEstadoInvalido")
		}
	})
}

// ==========================================
// PRUEBAS DE SEGUIMIENTO
// ==========================================

func TestSeguimiento(t *testing.T) {
	t.Run("Crear seguimiento", func(t *testing.T) {
		s, err := NuevoSeguimiento(1, 2)
		if err != nil {
			t.Fatal(err)
		}

		if s.IDUsuario() != 1 || s.IDCanal() != 2 {
			t.Error("Los identificadores del seguimiento son incorrectos")
		}

		if _, err := time.Parse(FormatoFecha, s.Fecha()); err != nil {
			t.Errorf("La fecha generada no es válida: %v", err)
		}
	})

	t.Run("Rechazar identificadores inválidos", func(t *testing.T) {
		casos := []struct {
			nombre  string
			usuario int
			canal   int
		}{
			{"Usuario inválido", 0, 2},
			{"Canal inválido", 1, 0},
			{"Ambos inválidos", 0, 0},
		}

		for _, c := range casos {
			_, err := NuevoSeguimiento(c.usuario, c.canal)
			if !errors.Is(err, ErrIDInvalido) {
				t.Errorf("%s: se esperaba ErrIDInvalido", c.nombre)
			}
		}
	})

	t.Run("Reconstruir seguimiento", func(t *testing.T) {
		s := ReconstruirSeguimiento(10, 1, 2, "2026-12-11")

		if s.ID() != 10 || s.IDUsuario() != 1 || s.IDCanal() != 2 {
			t.Error("Los datos reconstruidos son incorrectos")
		}

		if s.Fecha() != "2026-12-11" {
			t.Error("La fecha reconstruida es incorrecta")
		}
	})

	t.Run("Asignar identificador", func(t *testing.T) {
		s, err := NuevoSeguimiento(1, 2)
		if err != nil {
			t.Fatal(err)
		}

		s.AsignarID(15)

		if s.ID() != 15 {
			t.Error("No se asignó correctamente el identificador")
		}
	})
}
