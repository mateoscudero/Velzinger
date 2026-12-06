package domain

import "time"

// Seguimiento: un usuario sigue un canal.
type Seguimiento struct {
	id        int
	idUsuario int
	idCanal   int
	fecha     string
}

// NuevoSeguimiento registra la fecha actual automáticamente.
func NuevoSeguimiento(idUsuario, idCanal int) (*Seguimiento, error) {
	if idUsuario <= 0 || idCanal <= 0 {
		return nil, ErrIDInvalido
	}
	return &Seguimiento{idUsuario: idUsuario, idCanal: idCanal, fecha: time.Now().Format(FormatoFecha)}, nil
}

func ReconstruirSeguimiento(id, idUsuario, idCanal int, fecha string) *Seguimiento {
	return &Seguimiento{id: id, idUsuario: idUsuario, idCanal: idCanal, fecha: fecha}
}

func (s *Seguimiento) ID() int          { return s.id }
func (s *Seguimiento) IDUsuario() int   { return s.idUsuario }
func (s *Seguimiento) IDCanal() int     { return s.idCanal }
func (s *Seguimiento) Fecha() string    { return s.fecha }
func (s *Seguimiento) AsignarID(id int) { s.id = id }
