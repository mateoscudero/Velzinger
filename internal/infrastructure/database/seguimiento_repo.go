package database

import (
	"database/sql"

	"velzinger/internal/domain"
)

type SeguimientoRepoSQLite struct{ db *sql.DB }

func NuevoSeguimientoRepo(db *sql.DB) *SeguimientoRepoSQLite { return &SeguimientoRepoSQLite{db: db} }

func (r *SeguimientoRepoSQLite) Guardar(s *domain.Seguimiento) error {
	res, err := r.db.Exec(
		`INSERT INTO seguimientos (id_usuario, id_canal, fecha_seguimiento) VALUES (?, ?, ?)`,
		s.IDUsuario(), s.IDCanal(), s.Fecha())
	if err != nil {
		return traducir(err) // UNIQUE(id_usuario, id_canal) -> ErrDuplicado
	}
	id, err := res.LastInsertId()
	if err != nil {
		return traducir(err)
	}
	s.AsignarID(int(id))
	return nil
}

func (r *SeguimientoRepoSQLite) ListarPorUsuario(idUsuario int) ([]*domain.Seguimiento, error) {
	rows, err := r.db.Query(
		`SELECT id_seguimiento, id_canal, fecha_seguimiento FROM seguimientos WHERE id_usuario = ? ORDER BY id_seguimiento`,
		idUsuario)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Seguimiento
	for rows.Next() {
		var id, idCanal int
		var fecha sql.NullString
		if err := rows.Scan(&id, &idCanal, &fecha); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirSeguimiento(id, idUsuario, idCanal, fecha.String))
	}
	return lista, traducir(rows.Err())
}

// Listar devuelve los seguimientos de todos los usuarios.
func (r *SeguimientoRepoSQLite) Listar() ([]*domain.Seguimiento, error) {
	rows, err := r.db.Query(
		`SELECT id_seguimiento, id_usuario, id_canal, fecha_seguimiento FROM seguimientos ORDER BY id_seguimiento`)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Seguimiento
	for rows.Next() {
		var id, idUsuario, idCanal int
		var fecha sql.NullString
		if err := rows.Scan(&id, &idUsuario, &idCanal, &fecha); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirSeguimiento(id, idUsuario, idCanal, fecha.String))
	}
	return lista, traducir(rows.Err())
}

func (r *SeguimientoRepoSQLite) Eliminar(idUsuario, idCanal int) error {
	return unaFila(r.db.Exec(
		`DELETE FROM seguimientos WHERE id_usuario = ? AND id_canal = ?`, idUsuario, idCanal))
}
