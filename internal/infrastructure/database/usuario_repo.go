package database

import (
	"database/sql"

	"velzinger/internal/domain"
)

// UsuarioRepoSQLite implementa application.UsuarioRepository.
type UsuarioRepoSQLite struct{ db *sql.DB }

func NuevoUsuarioRepo(db *sql.DB) *UsuarioRepoSQLite { return &UsuarioRepoSQLite{db: db} }

func (r *UsuarioRepoSQLite) Guardar(u *domain.Usuario) error {
	res, err := r.db.Exec(
		`INSERT INTO usuarios (nombre, correo, password_hash, rol) VALUES (?, ?, ?, ?)`,
		u.Nombre(), u.Correo(), u.PasswordHash(), u.Rol())
	if err != nil {
		return traducir(err) // aquí la restricción UNIQUE del correo pasa a ErrDuplicado
	}
	id, err := res.LastInsertId()
	if err != nil {
		return traducir(err)
	}
	u.AsignarID(int(id))
	return nil
}

func (r *UsuarioRepoSQLite) BuscarPorID(id int) (*domain.Usuario, error) {
	var nombre, correo, hash, rol string
	err := r.db.QueryRow(
		`SELECT nombre, correo, password_hash, rol FROM usuarios WHERE id_usuario = ?`, id).
		Scan(&nombre, &correo, &hash, &rol)
	if err != nil {
		return nil, noFila(err)
	}
	return domain.ReconstruirUsuario(id, nombre, correo, hash, rol), nil
}

func (r *UsuarioRepoSQLite) Listar() ([]*domain.Usuario, error) {
	rows, err := r.db.Query(`SELECT id_usuario, nombre, correo, password_hash, rol FROM usuarios ORDER BY id_usuario`)
	if err != nil {
		return nil, traducir(err)
	}
	defer rows.Close()

	var lista []*domain.Usuario
	for rows.Next() {
		var id int
		var nombre, correo, hash, rol string
		if err := rows.Scan(&id, &nombre, &correo, &hash, &rol); err != nil {
			return nil, traducir(err)
		}
		lista = append(lista, domain.ReconstruirUsuario(id, nombre, correo, hash, rol))
	}
	return lista, traducir(rows.Err())
}

func (r *UsuarioRepoSQLite) Actualizar(u *domain.Usuario) error {
	return unaFila(r.db.Exec(
		`UPDATE usuarios SET nombre = ?, correo = ? WHERE id_usuario = ?`,
		u.Nombre(), u.Correo(), u.ID()))
}

func (r *UsuarioRepoSQLite) Eliminar(id int) error {
	return unaFila(r.db.Exec(`DELETE FROM usuarios WHERE id_usuario = ?`, id))
}
