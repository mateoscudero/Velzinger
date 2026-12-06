package application

import (
	"errors"

	"velzinger/internal/domain"
)

// UsuarioRepository es el contrato de almacenamiento de usuarios.
// El servicio depende de esta interfaz, no de SQLite.
type UsuarioRepository interface {
	Guardar(u *domain.Usuario) error
	BuscarPorID(id int) (*domain.Usuario, error)
	Listar() ([]*domain.Usuario, error)
	Actualizar(u *domain.Usuario) error
	Eliminar(id int) error
}

type UsuarioService struct {
	repo UsuarioRepository
}

func NuevoUsuarioService(repo UsuarioRepository) *UsuarioService {
	return &UsuarioService{repo: repo}
}

// Registrar valida los datos, protege la contraseña y guarda el usuario.
func (s *UsuarioService) Registrar(nombre, correo, password string) (*domain.Usuario, error) {
	if len(password) < 6 {
		return nil, errors.New("la contraseña debe tener al menos 6 caracteres")
	}
	hash, err := hashear(password)
	if err != nil {
		return nil, err
	}
	u, err := domain.NuevoUsuario(nombre, correo, hash, domain.RolUsuario)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Guardar(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UsuarioService) Listar() ([]*domain.Usuario, error) { return s.repo.Listar() }

func (s *UsuarioService) Actualizar(id int, nombre, correo string) error {
	u, err := s.repo.BuscarPorID(id)
	if err != nil {
		return err
	}
	if err := u.Editar(nombre, correo); err != nil {
		return err
	}
	return s.repo.Actualizar(u)
}

func (s *UsuarioService) Eliminar(id int) error { return s.repo.Eliminar(id) }
