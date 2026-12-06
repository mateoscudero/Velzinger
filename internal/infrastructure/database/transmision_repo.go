package database

import (
	"database/sql"

	"velzinger/internal/domain"
)

type TransmisionRepoSQLite struct{ db *sql.DB }

func NuevoTransmisionRepo(db *sql.DB) *TransmisionRepoSQLite { return &TransmisionRepoSQLite{db: db} }

func (r *TransmisionRepoSQLite) Guardar(t *domain.Transmision) error {
	res, err := r.db.Exec(
		`INSERT INTO transmisiones (id_canal, id_videojuego, titulo, estado, fecha) VALUES (?, ?, ?, ?, ?)`,
		t.IDCanal(), t.IDVideojuego(), t.Titulo(), t.Estado(), t.Fecha())
	if err != nil {
		return traducir(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return traducir(err)
	}
	t.AsignarID(int(id))
	return nil
}

func (r *TransmisionRepoSQLite) BuscarPorID(id int) (*domain.Transmision, error) {
	var idCanal, idJuego int
	var titulo, estado string
	var fecha sql.NullString
	err := r.db.QueryRow(
		`SELECT id_canal, id_videojuego, titulo, estado, fecha FROM transmisiones WHERE id_transmision = ?`, id).
		Scan(&idCanal, &idJuego, &titulo, &estado, &fecha)
	if err != nil {
		return nil, noFila(err)
	}
	return domain.ReconstruirTransmision(id, idCanal, idJuego, titulo, estado, fecha.String), nil
}

func (r *TransmisionRepoSQLite) Listar() ([]*domain.Transmision, error) {
	rows, err := r.db.Query(`SELECT id_transmision, id_canal, id_videojuego, titulo, estado, fecha FROM transmisiones ORDER BY id_transmision`)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Transmision
	for rows.Next() {
		var id, idCanal, idJuego int
		var titulo, estado string
		var fecha sql.NullString
		if err := rows.Scan(&id, &idCanal, &idJuego, &titulo, &estado, &fecha); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirTransmision(id, idCanal, idJuego, titulo, estado, fecha.String))
	}
	return lista, traducir(rows.Err())
}

func (r *TransmisionRepoSQLite) Actualizar(t *domain.Transmision) error {
	return unaFila(r.db.Exec(
		`UPDATE transmisiones SET titulo = ?, estado = ?, fecha = ? WHERE id_transmision = ?`,
		t.Titulo(), t.Estado(), t.Fecha(), t.ID()))
}

func (r *TransmisionRepoSQLite) Eliminar(id int) error {
	return unaFila(r.db.Exec(`DELETE FROM transmisiones WHERE id_transmision = ?`, id))
}
