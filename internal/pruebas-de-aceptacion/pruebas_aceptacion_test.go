package aceptacion

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"velzinger/internal/application"
	"velzinger/internal/domain"
	"velzinger/internal/infrastructure/database"
)

// Prepara una base de datos temporal y los servicios del sistema.
func prepararSistema(t *testing.T) (
	*application.UsuarioService,
	*application.VideojuegoService,
	*application.CanalService,
	*application.TransmisionService,
	*application.SeguimientoService,
) {
	t.Helper()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "aceptacion.db"))
	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		t.Fatal(err)
	}

	if err := database.CreateTables(db); err != nil {
		db.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	usuarioRepo := database.NuevoUsuarioRepo(db)
	videojuegoRepo := database.NuevoVideojuegoRepo(db)
	canalRepo := database.NuevoCanalRepo(db)
	transmisionRepo := database.NuevoTransmisionRepo(db)
	seguimientoRepo := database.NuevoSeguimientoRepo(db)

	usuarioService := application.NuevoUsuarioService(usuarioRepo)
	videojuegoService := application.NuevoVideojuegoService(videojuegoRepo)
	canalService := application.NuevoCanalService(canalRepo, usuarioRepo)
	transmisionService := application.NuevoTransmisionService(
		transmisionRepo,
		canalRepo,
		videojuegoRepo,
	)
	seguimientoService := application.NuevoSeguimientoService(
		seguimientoRepo,
		usuarioRepo,
		canalRepo,
	)

	return usuarioService, videojuegoService, canalService,
		transmisionService, seguimientoService
}

// Comprueba el flujo principal de registro y programación.
func TestFlujoPrincipalDelSistema(t *testing.T) {
	usuarios, videojuegos, canales, transmisiones, seguimientos :=
		prepararSistema(t)

	// 1. Registrar al propietario del canal.
	propietario, err := usuarios.Registrar(
		"Carlos",
		"carlos@correo.com",
		"clave123",
	)
	if err != nil {
		t.Fatalf("no se pudo registrar el usuario: %v", err)
	}

	if propietario.ID() <= 0 {
		t.Fatal("el usuario no recibió un ID")
	}

	// 2. Comprobar que la contraseña no se guarda en texto plano.
	if propietario.PasswordHash() == "clave123" {
		t.Fatal("la contraseña no fue protegida")
	}

	// 3. Registrar un videojuego.
	juego, err := videojuegos.Crear(
		"Resident Evil 4",
		"Survival Horror",
		"Videojuego de terror y supervivencia",
	)
	if err != nil {
		t.Fatalf("no se pudo registrar el videojuego: %v", err)
	}

	// 4. Crear un canal para el propietario.
	canal, err := canales.Crear(
		propietario.ID(),
		"Canal Gamer",
		"Contenido de videojuegos",
	)
	if err != nil {
		t.Fatalf("no se pudo crear el canal: %v", err)
	}

	if canal.Estado() != domain.CanalActivo {
		t.Fatal("el canal debería estar activo inicialmente")
	}

	// 5. Programar una transmisión.
	transmision, err := transmisiones.Programar(
		canal.ID(),
		juego.ID(),
		"Jugando Resident Evil 4",
		"2026-12-20",
	)
	if err != nil {
		t.Fatalf("no se pudo programar la transmisión: %v", err)
	}

	if transmision.Estado() != domain.TransProgramada {
		t.Fatal("la transmisión debería estar programada")
	}

	// 6. Registrar otro usuario para seguir el canal.
	seguidor, err := usuarios.Registrar(
		"Pedro",
		"pedro@correo.com",
		"clave456",
	)
	if err != nil {
		t.Fatalf("no se pudo registrar al seguidor: %v", err)
	}

	// 7. El segundo usuario sigue el canal.
	err = seguimientos.Seguir(seguidor.ID(), canal.ID())
	if err != nil {
		t.Fatalf("no se pudo seguir el canal: %v", err)
	}

	// 8. Comprobar que el seguimiento quedó registrado.
	lista, err := seguimientos.ListarPorUsuario(seguidor.ID())
	if err != nil {
		t.Fatalf("no se pudieron consultar los seguimientos: %v", err)
	}

	if len(lista) != 1 {
		t.Fatalf("se esperaba 1 seguimiento, se encontraron %d", len(lista))
	}
}

// Comprueba que el sistema rechace operaciones no permitidas.
func TestReglasDeNegocioDelSistema(t *testing.T) {
	usuarios, videojuegos, canales, transmisiones, seguimientos :=
		prepararSistema(t)

	// Registrar propietario y seguidor.
	propietario, err := usuarios.Registrar(
		"Ana",
		"ana@correo.com",
		"clave123",
	)
	if err != nil {
		t.Fatal(err)
	}

	seguidor, err := usuarios.Registrar(
		"Luis",
		"luis@correo.com",
		"clave456",
	)
	if err != nil {
		t.Fatal(err)
	}

	// No permitir contraseñas demasiado cortas.
	_, err = usuarios.Registrar(
		"Usuario inválido",
		"invalido@correo.com",
		"123",
	)
	if err == nil {
		t.Fatal("se esperaba un error por contraseña corta")
	}

	// No permitir correos duplicados.
	_, err = usuarios.Registrar(
		"Otra Ana",
		"ana@correo.com",
		"clave789",
	)
	if !errors.Is(err, domain.ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado, se obtuvo: %v", err)
	}

	// Crear canal.
	canal, err := canales.Crear(
		propietario.ID(),
		"Canal de Ana",
		"Canal de videojuegos",
	)
	if err != nil {
		t.Fatal(err)
	}

	// No permitir que el propietario siga su propio canal.
	err = seguimientos.Seguir(propietario.ID(), canal.ID())
	if !errors.Is(err, domain.ErrAutoSeguimiento) {
		t.Fatalf("se esperaba ErrAutoSeguimiento, se obtuvo: %v", err)
	}

	// El seguidor puede seguir el canal.
	if err := seguimientos.Seguir(seguidor.ID(), canal.ID()); err != nil {
		t.Fatal(err)
	}

	// No permitir seguir dos veces el mismo canal.
	err = seguimientos.Seguir(seguidor.ID(), canal.ID())
	if !errors.Is(err, domain.ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado, se obtuvo: %v", err)
	}

	// Crear un videojuego.
	juego, err := videojuegos.Crear(
		"Minecraft",
		"Sandbox",
		"Juego de construcción",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Suspender el canal.
	if err := canales.CambiarEstado(canal.ID(), domain.CanalSuspendido); err != nil {
		t.Fatal(err)
	}

	// No permitir programar transmisiones en canales suspendidos.
	_, err = transmisiones.Programar(
		canal.ID(),
		juego.ID(),
		"Transmisión no permitida",
		"2026-12-25",
	)
	if !errors.Is(err, domain.ErrCanalInactivo) {
		t.Fatalf("se esperaba ErrCanalInactivo, se obtuvo: %v", err)
	}
}
