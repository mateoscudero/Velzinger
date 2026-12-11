package aceptacion

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"velzinger/internal/application"
	"velzinger/internal/domain"
	"velzinger/internal/infrastructure/database"
)

func TestRegistroUsuariosConcurrentes(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "concurrencia.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatal(err)
	}

	if err := database.CreateTables(db); err != nil {
		t.Fatal(err)
	}

	repo := database.NuevoUsuarioRepo(db)
	service := application.NuevoUsuarioService(repo)

	const cantidad = 10

	var wg sync.WaitGroup
	var mu sync.Mutex
	exitos := 0
	errores := 0

	wg.Add(cantidad)

	for i := 0; i < cantidad; i++ {
		go func(i int) {
			defer wg.Done()

			_, err := service.Registrar(
				fmt.Sprintf("Usuario%d", i),
				fmt.Sprintf("usuario%d@correo.com", i),
				"clave123",
			)

			mu.Lock()
			defer mu.Unlock()

			if err == nil {
				exitos++
			} else {
				errores++
			}
		}(i)
	}

	wg.Wait()

	if exitos != cantidad {
		t.Fatalf("se esperaban %d registros exitosos, se obtuvieron %d y %d errores", cantidad, exitos, errores)
	}

	usuarios, err := service.Listar()
	if err != nil {
		t.Fatal(err)
	}

	if len(usuarios) != cantidad {
		t.Fatalf("se esperaban %d usuarios, se encontraron %d", cantidad, len(usuarios))
	}
}

func TestCorreosDuplicadosConcurrentes(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "duplicados.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatal(err)
	}

	if err := database.CreateTables(db); err != nil {
		t.Fatal(err)
	}

	repo := database.NuevoUsuarioRepo(db)
	service := application.NuevoUsuarioService(repo)

	const cantidad = 10

	var wg sync.WaitGroup
	var mu sync.Mutex
	exitos := 0
	duplicados := 0
	otrosErrores := 0

	wg.Add(cantidad)

	for i := 0; i < cantidad; i++ {
		go func() {
			defer wg.Done()

			_, err := service.Registrar(
				"Usuario",
				"mismo@correo.com",
				"clave123",
			)

			mu.Lock()
			defer mu.Unlock()

			if err == nil {
				exitos++
			} else if errors.Is(err, domain.ErrDuplicado) {
				duplicados++
			} else {
				otrosErrores++
			}
		}()
	}

	wg.Wait()

	if exitos != 1 {
		t.Errorf("se esperaba exactamente un registro exitoso, se obtuvieron %d", exitos)
	}

	if duplicados != cantidad-1 {
		t.Errorf("se esperaban %d duplicados, se obtuvieron %d", cantidad-1, duplicados)
	}

	if otrosErrores != 0 {
		t.Errorf("se encontraron %d errores inesperados", otrosErrores)
	}
}
