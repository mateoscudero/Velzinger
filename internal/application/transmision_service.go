package application

import (
	"fmt"

	"velzinger/internal/domain"
)

type TransmisionRepository interface {
	Guardar(t *domain.Transmision) error
	BuscarPorID(id int) (*domain.Transmision, error)
	Listar() ([]*domain.Transmision, error)
	Actualizar(t *domain.Transmision) error
	Eliminar(id int) error
}

type TransmisionService struct {
	repo   TransmisionRepository
	canales CanalRepository
	juegos VideojuegoRepository
}

func NuevoTransmisionService(repo TransmisionRepository, canales CanalRepository, juegos VideojuegoRepository) *TransmisionService {
	return &TransmisionService{repo: repo, canales: canales, juegos: juegos}
}

// Programar aplica reglas de negocio: el canal y el videojuego deben existir
// y el canal debe estar activo.
func (s *TransmisionService) Programar(idCanal, idVideojuego int, titulo, fecha string) (*domain.Transmision, error) {
	canal, err := s.canales.BuscarPorID(idCanal)
	if err != nil {
		return nil, fmt.Errorf("canal %d: %w", idCanal, err)
	}
	if !canal.Activo() {
		return nil, domain.ErrCanalInactivo
	}
	if _, err := s.juegos.BuscarPorID(idVideojuego); err != nil {
		return nil, fmt.Errorf("videojuego %d: %w", idVideojuego, err)
	}
	t, err := domain.NuevaTransmision(idCanal, idVideojuego, titulo, fecha)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Guardar(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *TransmisionService) Listar() ([]*domain.Transmision, error) { return s.repo.Listar() }

func (s *TransmisionService) CambiarEstado(id int, estado string) error {
	t, err := s.repo.BuscarPorID(id)
	if err != nil {
		return err
	}
	if err := t.CambiarEstado(estado); err != nil {
		return err
	}
	return s.repo.Actualizar(t)
}

func (s *TransmisionService) Eliminar(id int) error { return s.repo.Eliminar(id) }
