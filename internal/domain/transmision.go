package domain

import "time"

const (
	TransProgramada = "programada"
	TransEnVivo     = "en_vivo"
	TransFinalizada = "finalizada"
)

// FormatoFecha es el formato esperado para las fechas (AAAA-MM-DD).
const FormatoFecha = "2006-01-02"

type Transmision struct {
	id           int
	idCanal      int
	idVideojuego int
	titulo       string
	estado       string
	fecha        string
}

func NuevaTransmision(idCanal, idVideojuego int, titulo, fecha string) (*Transmision, error) {
	if idCanal <= 0 || idVideojuego <= 0 {
		return nil, ErrIDInvalido
	}
	t := &Transmision{idCanal: idCanal, idVideojuego: idVideojuego, estado: TransProgramada}
	if err := t.Reprogramar(titulo, fecha); err != nil {
		return nil, err
	}
	return t, nil
}

func ReconstruirTransmision(id, idCanal, idVideojuego int, titulo, estado, fecha string) *Transmision {
	return &Transmision{id: id, idCanal: idCanal, idVideojuego: idVideojuego, titulo: titulo, estado: estado, fecha: fecha}
}

func (t *Transmision) ID() int           { return t.id }
func (t *Transmision) IDCanal() int      { return t.idCanal }
func (t *Transmision) IDVideojuego() int { return t.idVideojuego }
func (t *Transmision) Titulo() string    { return t.titulo }
func (t *Transmision) Estado() string    { return t.estado }
func (t *Transmision) Fecha() string     { return t.fecha }
func (t *Transmision) AsignarID(id int)  { t.id = id }

// Reprogramar valida título y fecha antes de cambiarlos.
func (t *Transmision) Reprogramar(titulo, fecha string) error {
	titulo = limpiar(titulo)
	if titulo == "" {
		return ErrTituloVacio
	}
	fecha = limpiar(fecha)
	if _, err := time.Parse(FormatoFecha, fecha); err != nil {
		return ErrFechaInvalida
	}
	t.titulo = titulo
	t.fecha = fecha
	return nil
}

func (t *Transmision) CambiarEstado(estado string) error {
	if estado != TransProgramada && estado != TransEnVivo && estado != TransFinalizada {
		return ErrEstadoInvalido
	}
	t.estado = estado
	return nil
}
