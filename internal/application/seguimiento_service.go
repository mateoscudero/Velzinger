package application

import (
	"fmt"

	"velzinger/internal/domain"
)

type SeguimientoRepository interface {
	Guardar(s *domain.Seguimiento) error
	ListarPorUsuario(idUsuario int) ([]*domain.Seguimiento, error)
	Listar() ([]*domain.Seguimiento, error)
	Eliminar(idUsuario, idCanal int) error
}

type SeguimientoService struct {
	repo     SeguimientoRepository
	usuarios UsuarioRepository
	canales  CanalRepository
}

func NuevoSeguimientoService(repo SeguimientoRepository, usuarios UsuarioRepository, canales CanalRepository) *SeguimientoService {
	return &SeguimientoService{repo: repo, usuarios: usuarios, canales: canales}
}

// Seguir comprueba que ambos existan y que nadie siga su propio canal.
// Si ya lo sigue, la restricción UNIQUE de la base de datos produce ErrDuplicado.
func (s *SeguimientoService) Seguir(idUsuario, idCanal int) error {
	if _, err := s.usuarios.BuscarPorID(idUsuario); err != nil {
		return fmt.Errorf("usuario %d: %w", idUsuario, err)
	}
	canal, err := s.canales.BuscarPorID(idCanal)
	if err != nil {
		return fmt.Errorf("canal %d: %w", idCanal, err)
	}
	if canal.IDUsuario() == idUsuario {
		return domain.ErrAutoSeguimiento
	}
	seg, err := domain.NuevoSeguimiento(idUsuario, idCanal)
	if err != nil {
		return err
	}
	return s.repo.Guardar(seg)
}

func (s *SeguimientoService) ListarPorUsuario(idUsuario int) ([]*domain.Seguimiento, error) {
	return s.repo.ListarPorUsuario(idUsuario)
}

// Listar devuelve todos los seguimientos de todos los usuarios.
func (s *SeguimientoService) Listar() ([]*domain.Seguimiento, error) {
	return s.repo.Listar()
}

func (s *SeguimientoService) DejarDeSeguir(idUsuario, idCanal int) error {
	return s.repo.Eliminar(idUsuario, idCanal)
}
