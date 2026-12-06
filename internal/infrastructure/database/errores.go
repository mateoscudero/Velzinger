package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"velzinger/internal/domain"
)

// traducir convierte los errores técnicos de SQLite en errores del dominio,
// para que las capas superiores no dependan del motor de base de datos.
func traducir(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "UNIQUE"):
		return domain.ErrDuplicado
	case strings.Contains(msg, "FOREIGN KEY"):
		return domain.ErrReferencia
	}
	return fmt.Errorf("error de base de datos: %w", err)
}

// unaFila devuelve ErrNoEncontrado cuando una consulta no afectó ninguna fila.
func unaFila(res sql.Result, err error) error {
	if err != nil {
		return traducir(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return traducir(err)
	}
	if n == 0 {
		return domain.ErrNoEncontrado
	}
	return nil
}

// noFila traduce sql.ErrNoRows a ErrNoEncontrado.
func noFila(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNoEncontrado
	}
	return traducir(err)
}
