package domain

const (
	CanalActivo     = "activo"
	CanalSuspendido = "suspendido"
)

// Canal pertenece a un usuario (idUsuario).
type Canal struct {
	id          int
	idUsuario   int
	nombre      string
	descripcion string
	estado      string
}

func NuevoCanal(idUsuario int, nombre, descripcion string) (*Canal, error) {
	if idUsuario <= 0 {
		return nil, ErrIDInvalido
	}
	c := &Canal{idUsuario: idUsuario, estado: CanalActivo}
	if err := c.Editar(nombre, descripcion); err != nil {
		return nil, err
	}
	return c, nil
}

func ReconstruirCanal(id, idUsuario int, nombre, descripcion, estado string) *Canal {
	return &Canal{id: id, idUsuario: idUsuario, nombre: nombre, descripcion: descripcion, estado: estado}
}

func (c *Canal) ID() int             { return c.id }
func (c *Canal) IDUsuario() int      { return c.idUsuario }
func (c *Canal) Nombre() string      { return c.nombre }
func (c *Canal) Descripcion() string { return c.descripcion }
func (c *Canal) Estado() string      { return c.estado }
func (c *Canal) Activo() bool        { return c.estado == CanalActivo }
func (c *Canal) AsignarID(id int)    { c.id = id }

func (c *Canal) Editar(nombre, descripcion string) error {
	nombre = limpiar(nombre)
	if nombre == "" {
		return ErrNombreVacio
	}
	c.nombre = nombre
	c.descripcion = limpiar(descripcion)
	return nil
}

func (c *Canal) CambiarEstado(estado string) error {
	if estado != CanalActivo && estado != CanalSuspendido {
		return ErrEstadoInvalido
	}
	c.estado = estado
	return nil
}
