package application

import "velzinger/internal/domain"

type VideojuegoRepository interface {
	Guardar(v *domain.Videojuego) error
	BuscarPorID(id int) (*domain.Videojuego, error)
	Listar() ([]*domain.Videojuego, error)
	Actualizar(v *domain.Videojuego) error
	Eliminar(id int) error
}

type VideojuegoService struct {
	repo VideojuegoRepository
}

func NuevoVideojuegoService(repo VideojuegoRepository) *VideojuegoService {
	return &VideojuegoService{repo: repo}
}

func (s *VideojuegoService) Crear(nombre, genero, descripcion string) (*domain.Videojuego, error) {
	v, err := domain.NuevoVideojuego(nombre, genero, descripcion)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Guardar(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *VideojuegoService) Listar() ([]*domain.Videojuego, error) { return s.repo.Listar() }

func (s *VideojuegoService) Actualizar(id int, nombre, genero, descripcion string) error {
	v, err := s.repo.BuscarPorID(id)
	if err != nil {
		return err
	}
	if err := v.Editar(nombre, genero, descripcion); err != nil {
		return err
	}
	return s.repo.Actualizar(v)
}

func (s *VideojuegoService) Eliminar(id int) error { return s.repo.Eliminar(id) }
