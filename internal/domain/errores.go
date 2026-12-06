package domain

import (
	"errors"
	"strings"
)

// Errores del dominio. Las capas superiores los comparan con errors.Is,
// y sus mensajes ya están pensados para mostrarse al usuario.
var (
	ErrNombreVacio     = errors.New("el nombre no puede estar vacío")
	ErrCorreoInvalido  = errors.New("el correo no es válido")
	ErrRolInvalido     = errors.New("el rol debe ser 'usuario' o 'admin'")
	ErrTituloVacio     = errors.New("el título no puede estar vacío")
	ErrEstadoInvalido  = errors.New("el estado no es válido")
	ErrFechaInvalida   = errors.New("la fecha no es válida (use el formato AAAA-MM-DD)")
	ErrIDInvalido      = errors.New("el identificador no es válido")
	ErrNoEncontrado    = errors.New("el registro no existe")
	ErrDuplicado       = errors.New("ya existe un registro con esos datos")
	ErrReferencia      = errors.New("la operación choca con una relación existente (el registro está en uso o no existe)")
	ErrCanalInactivo   = errors.New("el canal no está activo")
	ErrAutoSeguimiento = errors.New("no puedes seguir tu propio canal")
)

// limpiar quita espacios al inicio y al final de un texto.
func limpiar(s string) string { return strings.TrimSpace(s) }
