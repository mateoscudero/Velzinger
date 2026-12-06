package domain

import "strings"

const (
	RolUsuario = "usuario"
	RolAdmin   = "admin"
)

// Usuario encapsula sus datos: los campos son privados (minúscula) y solo
// se modifican mediante métodos que validan la información.
type Usuario struct {
	id           int
	nombre       string
	correo       string
	passwordHash string
	rol          string
}

// NuevoUsuario es el único camino para crear un Usuario válido.
func NuevoUsuario(nombre, correo, passwordHash, rol string) (*Usuario, error) {
	u := &Usuario{passwordHash: passwordHash}
	if err := u.Editar(nombre, correo); err != nil {
		return nil, err
	}
	if err := u.CambiarRol(rol); err != nil {
		return nil, err
	}
	return u, nil
}

// ReconstruirUsuario recrea un Usuario leído de la base de datos
// (los datos ya fueron validados cuando se guardaron).
func ReconstruirUsuario(id int, nombre, correo, hash, rol string) *Usuario {
	return &Usuario{id: id, nombre: nombre, correo: correo, passwordHash: hash, rol: rol}
}

func (u *Usuario) ID() int              { return u.id }
func (u *Usuario) Nombre() string       { return u.nombre }
func (u *Usuario) Correo() string       { return u.correo }
func (u *Usuario) PasswordHash() string { return u.passwordHash }
func (u *Usuario) Rol() string          { return u.rol }

// AsignarID lo usa el repositorio después de insertar en la base de datos.
func (u *Usuario) AsignarID(id int) { u.id = id }

// Editar valida y cambia nombre y correo a la vez.
func (u *Usuario) Editar(nombre, correo string) error {
	nombre = limpiar(nombre)
	correo = strings.ToLower(limpiar(correo))
	if nombre == "" {
		return ErrNombreVacio
	}
	// Validación sencilla: debe tener "@" y un punto después de la arroba.
	arroba := strings.Index(correo, "@")
	if arroba < 1 || !strings.Contains(correo[arroba:], ".") || strings.Contains(correo, " ") {
		return ErrCorreoInvalido
	}
	u.nombre = nombre
	u.correo = correo
	return nil
}

func (u *Usuario) CambiarRol(rol string) error {
	if rol != RolUsuario && rol != RolAdmin {
		return ErrRolInvalido
	}
	u.rol = rol
	return nil
}
