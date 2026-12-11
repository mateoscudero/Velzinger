package database

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"velzinger/internal/domain"
)

// crearDBPruebas crea una base SQLite temporal para cada prueba.
func crearDBPruebas(t *testing.T) *sql.DB {
	t.Helper()

	ruta := filepath.Join(t.TempDir(), "integracion.db")

	db, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatalf("No se pudo abrir SQLite: %v", err)
	}

	// Mantiene una sola conexión para conservar PRAGMA foreign_keys.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		t.Fatalf("No se pudieron activar las claves foráneas: %v", err)
	}

	if err := CreateTables(db); err != nil {
		db.Close()
		t.Fatalf("No se pudieron crear las tablas: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

// crearUsuarioPrueba registra un usuario para utilizarlo en otras pruebas.
func crearUsuarioPrueba(t *testing.T, db *sql.DB, correo string) *domain.Usuario {
	t.Helper()

	u, err := domain.NuevoUsuario(
		"Usuario de prueba",
		correo,
		"hash123",
		domain.RolUsuario,
	)
	if err != nil {
		t.Fatalf("No se pudo crear el usuario: %v", err)
	}

	if err := NuevoUsuarioRepo(db).Guardar(u); err != nil {
		t.Fatalf("No se pudo guardar el usuario: %v", err)
	}

	return u
}

// PRUEBAS DE INTEGRACIÓN DE USUARIOS
func TestIntegracionUsuarios(t *testing.T) {
	db := crearDBPruebas(t)
	repo := NuevoUsuarioRepo(db)

	u, err := domain.NuevoUsuario(
		"Mateo",
		"mateo@test.com",
		"hash123",
		domain.RolUsuario,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Guardar
	if err := repo.Guardar(u); err != nil {
		t.Fatalf("Error al guardar usuario: %v", err)
	}

	if u.ID() <= 0 {
		t.Fatal("El usuario no recibió un ID")
	}

	// Buscar
	encontrado, err := repo.BuscarPorID(u.ID())
	if err != nil {
		t.Fatalf("Error al buscar usuario: %v", err)
	}

	if encontrado.Nombre() != "Mateo" {
		t.Errorf("Nombre incorrecto: %s", encontrado.Nombre())
	}

	// Listar
	lista, err := repo.Listar()
	if err != nil {
		t.Fatalf("Error al listar usuarios: %v", err)
	}

	if len(lista) != 1 {
		t.Errorf("Se esperaba 1 usuario, se encontraron %d", len(lista))
	}

	// Correo duplicado
	duplicado, _ := domain.NuevoUsuario(
		"Otro usuario",
		"mateo@test.com",
		"hash456",
		domain.RolUsuario,
	)

	err = repo.Guardar(duplicado)
	if !errors.Is(err, domain.ErrDuplicado) {
		t.Errorf("Se esperaba ErrDuplicado, se obtuvo: %v", err)
	}

	// Actualizar
	if err := u.Editar("Mateo actualizado", "nuevo@test.com"); err != nil {
		t.Fatal(err)
	}

	if err := repo.Actualizar(u); err != nil {
		t.Fatalf("Error al actualizar usuario: %v", err)
	}

	actualizado, err := repo.BuscarPorID(u.ID())
	if err != nil {
		t.Fatal(err)
	}

	if actualizado.Nombre() != "Mateo actualizado" ||
		actualizado.Correo() != "nuevo@test.com" {
		t.Error("Los datos del usuario no se actualizaron correctamente")
	}

	// Eliminar
	if err := repo.Eliminar(u.ID()); err != nil {
		t.Fatalf("Error al eliminar usuario: %v", err)
	}

	_, err = repo.BuscarPorID(u.ID())
	if !errors.Is(err, domain.ErrNoEncontrado) {
		t.Errorf("Se esperaba ErrNoEncontrado, se obtuvo: %v", err)
	}
}

// PRUEBAS DE INTEGRACIÓN DE VIDEOJUEGOS
func TestIntegracionVideojuegos(t *testing.T) {
	db := crearDBPruebas(t)
	repo := NuevoVideojuegoRepo(db)

	v, err := domain.NuevoVideojuego(
		"Elden Ring",
		"RPG",
		"Mundo abierto",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Guardar
	if err := repo.Guardar(v); err != nil {
		t.Fatalf("Error al guardar videojuego: %v", err)
	}

	if v.ID() <= 0 {
		t.Fatal("El videojuego no recibió un ID")
	}

	// Buscar
	encontrado, err := repo.BuscarPorID(v.ID())
	if err != nil {
		t.Fatal(err)
	}

	if encontrado.Nombre() != "Elden Ring" {
		t.Error("El nombre del videojuego es incorrecto")
	}

	// Listar
	lista, err := repo.Listar()
	if err != nil {
		t.Fatal(err)
	}

	if len(lista) != 1 {
		t.Errorf("Se esperaba 1 videojuego, se encontraron %d", len(lista))
	}

	// Actualizar
	if err := v.Editar(
		"Dark Souls",
		"Acción",
		"Juego actualizado",
	); err != nil {
		t.Fatal(err)
	}

	if err := repo.Actualizar(v); err != nil {
		t.Fatalf("Error al actualizar videojuego: %v", err)
	}

	actualizado, err := repo.BuscarPorID(v.ID())
	if err != nil {
		t.Fatal(err)
	}

	if actualizado.Nombre() != "Dark Souls" ||
		actualizado.Genero() != "Acción" ||
		actualizado.Descripcion() != "Juego actualizado" {
		t.Error("Los datos del videojuego no se actualizaron correctamente")
	}

	// Eliminar
	if err := repo.Eliminar(v.ID()); err != nil {
		t.Fatalf("Error al eliminar videojuego: %v", err)
	}

	_, err = repo.BuscarPorID(v.ID())
	if !errors.Is(err, domain.ErrNoEncontrado) {
		t.Errorf("Se esperaba ErrNoEncontrado, se obtuvo: %v", err)
	}
}

// PRUEBAS DE INTEGRACIÓN DE CANALES
func TestIntegracionCanales(t *testing.T) {
	db := crearDBPruebas(t)
	repo := NuevoCanalRepo(db)

	u := crearUsuarioPrueba(t, db, "canal@test.com")

	c, err := domain.NuevoCanal(
		u.ID(),
		"Mi canal",
		"Canal de videojuegos",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Guardar
	if err := repo.Guardar(c); err != nil {
		t.Fatalf("Error al guardar canal: %v", err)
	}

	if c.ID() <= 0 {
		t.Fatal("El canal no recibió un ID")
	}

	// Buscar
	encontrado, err := repo.BuscarPorID(c.ID())
	if err != nil {
		t.Fatal(err)
	}

	if encontrado.Nombre() != "Mi canal" {
		t.Error("El nombre del canal es incorrecto")
	}

	// Listar
	lista, err := repo.Listar()
	if err != nil {
		t.Fatal(err)
	}

	if len(lista) != 1 {
		t.Errorf("Se esperaba 1 canal, se encontraron %d", len(lista))
	}

	// Actualizar
	if err := c.Editar("Canal actualizado", "Nueva descripción"); err != nil {
		t.Fatal(err)
	}

	if err := c.CambiarEstado(domain.CanalSuspendido); err != nil {
		t.Fatal(err)
	}

	if err := repo.Actualizar(c); err != nil {
		t.Fatalf("Error al actualizar canal: %v", err)
	}

	actualizado, err := repo.BuscarPorID(c.ID())
	if err != nil {
		t.Fatal(err)
	}

	if actualizado.Nombre() != "Canal actualizado" ||
		actualizado.Descripcion() != "Nueva descripción" ||
		actualizado.Estado() != domain.CanalSuspendido {
		t.Error("Los datos del canal no se actualizaron correctamente")
	}

	// Comprobar clave foránea
	cInvalido, _ := domain.NuevoCanal(
		999,
		"Canal inválido",
		"Usuario inexistente",
	)

	err = repo.Guardar(cInvalido)
	if !errors.Is(err, domain.ErrReferencia) {
		t.Errorf("Se esperaba ErrReferencia, se obtuvo: %v", err)
	}

	// Eliminar
	if err := repo.Eliminar(c.ID()); err != nil {
		t.Fatalf("Error al eliminar canal: %v", err)
	}

	_, err = repo.BuscarPorID(c.ID())
	if !errors.Is(err, domain.ErrNoEncontrado) {
		t.Errorf("Se esperaba ErrNoEncontrado, se obtuvo: %v", err)
	}
}

// PRUEBAS DE INTEGRACIÓN DE TRANSMISIONES
func TestIntegracionTransmisiones(t *testing.T) {
	db := crearDBPruebas(t)
	repo := NuevoTransmisionRepo(db)

	u := crearUsuarioPrueba(t, db, "transmision@test.com")

	c, err := domain.NuevoCanal(
		u.ID(),
		"Canal de prueba",
		"Descripción",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := NuevoCanalRepo(db).Guardar(c); err != nil {
		t.Fatal(err)
	}

	v, err := domain.NuevoVideojuego(
		"Elden Ring",
		"RPG",
		"Juego de prueba",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := NuevoVideojuegoRepo(db).Guardar(v); err != nil {
		t.Fatal(err)
	}

	tr, err := domain.NuevaTransmision(
		c.ID(),
		v.ID(),
		"Primera transmisión",
		"2026-12-15",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Guardar
	if err := repo.Guardar(tr); err != nil {
		t.Fatalf("Error al guardar transmisión: %v", err)
	}

	if tr.ID() <= 0 {
		t.Fatal("La transmisión no recibió un ID")
	}

	// Buscar
	encontrada, err := repo.BuscarPorID(tr.ID())
	if err != nil {
		t.Fatal(err)
	}

	if encontrada.Titulo() != "Primera transmisión" {
		t.Error("El título de la transmisión es incorrecto")
	}

	// Listar
	lista, err := repo.Listar()
	if err != nil {
		t.Fatal(err)
	}

	if len(lista) != 1 {
		t.Errorf("Se esperaba 1 transmisión, se encontraron %d", len(lista))
	}

	// Actualizar
	if err := tr.Reprogramar(
		"Transmisión actualizada",
		"2026-12-20",
	); err != nil {
		t.Fatal(err)
	}

	if err := tr.CambiarEstado(domain.TransEnVivo); err != nil {
		t.Fatal(err)
	}

	if err := repo.Actualizar(tr); err != nil {
		t.Fatalf("Error al actualizar transmisión: %v", err)
	}

	actualizada, err := repo.BuscarPorID(tr.ID())
	if err != nil {
		t.Fatal(err)
	}

	if actualizada.Titulo() != "Transmisión actualizada" ||
		actualizada.Fecha() != "2026-12-20" ||
		actualizada.Estado() != domain.TransEnVivo {
		t.Error("Los datos de la transmisión no se actualizaron correctamente")
	}

	// Comprobar clave foránea
	trInvalida, _ := domain.NuevaTransmision(
		999,
		v.ID(),
		"Transmisión inválida",
		"2026-12-25",
	)

	err = repo.Guardar(trInvalida)
	if !errors.Is(err, domain.ErrReferencia) {
		t.Errorf("Se esperaba ErrReferencia, se obtuvo: %v", err)
	}

	// Eliminar
	if err := repo.Eliminar(tr.ID()); err != nil {
		t.Fatalf("Error al eliminar transmisión: %v", err)
	}

	_, err = repo.BuscarPorID(tr.ID())
	if !errors.Is(err, domain.ErrNoEncontrado) {
		t.Errorf("Se esperaba ErrNoEncontrado, se obtuvo: %v", err)
	}
}

// PRUEBAS DE INTEGRACIÓN DE SEGUIMIENTOS
func TestIntegracionSeguimientos(t *testing.T) {
	db := crearDBPruebas(t)
	repo := NuevoSeguimientoRepo(db)

	u := crearUsuarioPrueba(t, db, "seguimiento@test.com")

	c, err := domain.NuevoCanal(
		u.ID(),
		"Canal seguido",
		"Descripción",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := NuevoCanalRepo(db).Guardar(c); err != nil {
		t.Fatal(err)
	}

	s, err := domain.NuevoSeguimiento(u.ID(), c.ID())
	if err != nil {
		t.Fatal(err)
	}

	// Guardar
	if err := repo.Guardar(s); err != nil {
		t.Fatalf("Error al guardar seguimiento: %v", err)
	}

	if s.ID() <= 0 {
		t.Fatal("El seguimiento no recibió un ID")
	}

	// Listar por usuario
	listaUsuario, err := repo.ListarPorUsuario(u.ID())
	if err != nil {
		t.Fatal(err)
	}

	if len(listaUsuario) != 1 {
		t.Errorf("Se esperaba 1 seguimiento, se encontraron %d", len(listaUsuario))
	}

	// Listar todos
	lista, err := repo.Listar()
	if err != nil {
		t.Fatal(err)
	}

	if len(lista) != 1 {
		t.Errorf("Se esperaba 1 seguimiento, se encontraron %d", len(lista))
	}

	// Comprobar seguimiento duplicado
	duplicado, _ := domain.NuevoSeguimiento(u.ID(), c.ID())

	err = repo.Guardar(duplicado)
	if !errors.Is(err, domain.ErrDuplicado) {
		t.Errorf("Se esperaba ErrDuplicado, se obtuvo: %v", err)
	}

	// Comprobar clave foránea
	invalido, _ := domain.NuevoSeguimiento(999, c.ID())

	err = repo.Guardar(invalido)
	if !errors.Is(err, domain.ErrReferencia) {
		t.Errorf("Se esperaba ErrReferencia, se obtuvo: %v", err)
	}

	// Eliminar seguimiento
	if err := repo.Eliminar(u.ID(), c.ID()); err != nil {
		t.Fatalf("Error al eliminar seguimiento: %v", err)
	}

	listaFinal, err := repo.ListarPorUsuario(u.ID())
	if err != nil {
		t.Fatal(err)
	}

	if len(listaFinal) != 0 {
		t.Error("El seguimiento no se eliminó correctamente")
	}
}
