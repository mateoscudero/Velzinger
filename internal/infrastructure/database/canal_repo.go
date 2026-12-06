package database

import (
	"database/sql"

	"velzinger/internal/domain"
)

type CanalRepoSQLite struct{ db *sql.DB }

func NuevoCanalRepo(db *sql.DB) *CanalRepoSQLite { return &CanalRepoSQLite{db: db} }

func (r *CanalRepoSQLite) Guardar(c *domain.Canal) error {
	res, err := r.db.Exec(
		`INSERT INTO canales (id_usuario, nombre, descripcion, estado) VALUES (?, ?, ?, ?)`,
		c.IDUsuario(), c.Nombre(), c.Descripcion(), c.Estado())
	if err != nil {
		return traducir(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return traducir(err)
	}
	c.AsignarID(int(id))
	return nil
}

func (r *CanalRepoSQLite) BuscarPorID(id int) (*domain.Canal, error) {
	var idUsuario int
	var nombre, estado string
	var descripcion sql.NullString
	err := r.db.QueryRow(
		`SELECT id_usuario, nombre, descripcion, estado FROM canales WHERE id_canal = ?`, id).
		Scan(&idUsuario, &nombre, &descripcion, &estado)
	if err != nil {
		return nil, noFila(err)
	}
	return domain.ReconstruirCanal(id, idUsuario, nombre, descripcion.String, estado), nil
}

func (r *CanalRepoSQLite) Listar() ([]*domain.Canal, error) {
	rows, err := r.db.Query(`SELECT id_canal, id_usuario, nombre, descripcion, estado FROM canales ORDER BY id_canal`)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Canal
	for rows.Next() {
		var id, idUsuario int
		var nombre, estado string
		var descripcion sql.NullString
		if err := rows.Scan(&id, &idUsuario, &nombre, &descripcion, &estado); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirCanal(id, idUsuario, nombre, descripcion.String, estado))
	}
	return lista, traducir(rows.Err())
}

func (r *CanalRepoSQLite) Actualizar(c *domain.Canal) error {
	return unaFila(r.db.Exec(
		`UPDATE canales SET nombre = ?, descripcion = ?, estado = ? WHERE id_canal = ?`,
		c.Nombre(), c.Descripcion(), c.Estado(), c.ID()))
}

func (r *CanalRepoSQLite) Eliminar(id int) error {
	return unaFila(r.db.Exec(`DELETE FROM canales WHERE id_canal = ?`, id))
}
