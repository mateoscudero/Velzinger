package application

import (
	"fmt"

	"velzinger/internal/domain"
)

type CanalRepository interface {
	Guardar(c *domain.Canal) error
	BuscarPorID(id int) (*domain.Canal, error)
	Listar() ([]*domain.Canal, error)
	Actualizar(c *domain.Canal) error
	Eliminar(id int) error
}

type CanalService struct {
	repo     CanalRepository
	usuarios UsuarioRepository // para comprobar que el dueño existe
}

func NuevoCanalService(repo CanalRepository, usuarios UsuarioRepository) *CanalService {
	return &CanalService{repo: repo, usuarios: usuarios}
}

// Crear comprueba que el usuario dueño exista antes de guardar el canal.
func (s *CanalService) Crear(idUsuario int, nombre, descripcion string) (*domain.Canal, error) {
	if _, err := s.usuarios.BuscarPorID(idUsuario); err != nil {
		return nil, fmt.Errorf("usuario %d: %w", idUsuario, err)
	}
	c, err := domain.NuevoCanal(idUsuario, nombre, descripcion)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Guardar(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CanalService) Listar() ([]*domain.Canal, error) { return s.repo.Listar() }

func (s *CanalService) Actualizar(id int, nombre, descripcion string) error {
	c, err := s.repo.BuscarPorID(id)
	if err != nil {
		return err
	}
	if err := c.Editar(nombre, descripcion); err != nil {
		return err
	}
	return s.repo.Actualizar(c)
}

func (s *CanalService) CambiarEstado(id int, estado string) error {
	c, err := s.repo.BuscarPorID(id)
	if err != nil {
		return err
	}
	if err := c.CambiarEstado(estado); err != nil {
		return err
	}
	return s.repo.Actualizar(c)
}

func (s *CanalService) Eliminar(id int) error { return s.repo.Eliminar(id) }
