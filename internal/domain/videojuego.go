package domain

// Videojuego: campos privados, acceso mediante métodos.
type Videojuego struct {
	id          int
	nombre      string
	genero      string
	descripcion string
}

func NuevoVideojuego(nombre, genero, descripcion string) (*Videojuego, error) {
	v := &Videojuego{}
	if err := v.Editar(nombre, genero, descripcion); err != nil {
		return nil, err
	}
	return v, nil
}

func ReconstruirVideojuego(id int, nombre, genero, descripcion string) *Videojuego {
	return &Videojuego{id: id, nombre: nombre, genero: genero, descripcion: descripcion}
}

func (v *Videojuego) ID() int             { return v.id }
func (v *Videojuego) Nombre() string      { return v.nombre }
func (v *Videojuego) Genero() string      { return v.genero }
func (v *Videojuego) Descripcion() string { return v.descripcion }
func (v *Videojuego) AsignarID(id int)    { v.id = id }

func (v *Videojuego) Editar(nombre, genero, descripcion string) error {
	nombre = limpiar(nombre)
	if nombre == "" {
		return ErrNombreVacio
	}
	v.nombre = nombre
	v.genero = limpiar(genero)
	v.descripcion = limpiar(descripcion)
	return nil
}
