package database

import (
	"database/sql"

	"velzinger/internal/domain"
)

type VideojuegoRepoSQLite struct{ db *sql.DB }

func NuevoVideojuegoRepo(db *sql.DB) *VideojuegoRepoSQLite { return &VideojuegoRepoSQLite{db: db} }

func (r *VideojuegoRepoSQLite) Guardar(v *domain.Videojuego) error {
	res, err := r.db.Exec(
		`INSERT INTO videojuegos (nombre, genero, descripcion) VALUES (?, ?, ?)`,
		v.Nombre(), v.Genero(), v.Descripcion())
	if err != nil {
		return traducir(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return traducir(err)
	}
	v.AsignarID(int(id))
	return nil
}

func (r *VideojuegoRepoSQLite) BuscarPorID(id int) (*domain.Videojuego, error) {
	var nombre string
	var genero, descripcion sql.NullString // columnas que aceptan NULL
	err := r.db.QueryRow(
		`SELECT nombre, genero, descripcion FROM videojuegos WHERE id_videojuego = ?`, id).
		Scan(&nombre, &genero, &descripcion)
	if err != nil {
		return nil, noFila(err)
	}
	return domain.ReconstruirVideojuego(id, nombre, genero.String, descripcion.String), nil
}

func (r *VideojuegoRepoSQLite) Listar() ([]*domain.Videojuego, error) {
	rows, err := r.db.Query(`SELECT id_videojuego, nombre, genero, descripcion FROM videojuegos ORDER BY id_videojuego`)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Videojuego
	for rows.Next() {
		var id int
		var nombre string
		var genero, descripcion sql.NullString
		if err := rows.Scan(&id, &nombre, &genero, &descripcion); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirVideojuego(id, nombre, genero.String, descripcion.String))
	}
	return lista, traducir(rows.Err())
}

func (r *VideojuegoRepoSQLite) Actualizar(v *domain.Videojuego) error {
	return unaFila(r.db.Exec(
		`UPDATE videojuegos SET nombre = ?, genero = ?, descripcion = ? WHERE id_videojuego = ?`,
		v.Nombre(), v.Genero(), v.Descripcion(), v.ID()))
}

func (r *VideojuegoRepoSQLite) Eliminar(id int) error {
	return unaFila(r.db.Exec(`DELETE FROM videojuegos WHERE id_videojuego = ?`, id))
}
