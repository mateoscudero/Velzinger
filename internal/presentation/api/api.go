package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"velzinger/internal/application"
)

type API struct {
	usuarios      *application.UsuarioService
	videojuegos   *application.VideojuegoService
	canales       *application.CanalService
	transmisiones *application.TransmisionService
	seguimientos  *application.SeguimientoService
}

func Nueva(u *application.UsuarioService, v *application.VideojuegoService,
	c *application.CanalService, t *application.TransmisionService,
	s *application.SeguimientoService) *API {
	return &API{usuarios: u, videojuegos: v, canales: c, transmisiones: t, seguimientos: s}
}

// ---------- Usuarios ----------

type UsuarioDTO struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Rol    string `json:"rol"`
}

func (a *API) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	lista, err := a.usuarios.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []UsuarioDTO{}
	for _, u := range lista {
		out = append(out, UsuarioDTO{u.ID(), u.Nombre(), u.Correo(), u.Rol()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *API) crearUsuario(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nombre   string `json:"nombre"`
		Correo   string `json:"correo"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	u, err := a.usuarios.Registrar(in.Nombre, in.Correo, in.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(UsuarioDTO{u.ID(), u.Nombre(), u.Correo(), u.Rol()})
}

// ---------- Videojuegos ----------

type VideojuegoDTO struct {
	ID          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Genero      string `json:"genero"`
	Descripcion string `json:"descripcion"`
}

func (a *API) listarVideojuegos(w http.ResponseWriter, r *http.Request) {
	lista, err := a.videojuegos.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []VideojuegoDTO{}
	for _, v := range lista {
		out = append(out, VideojuegoDTO{v.ID(), v.Nombre(), v.Genero(), v.Descripcion()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *API) crearVideojuego(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nombre      string `json:"nombre"`
		Genero      string `json:"genero"`
		Descripcion string `json:"descripcion"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	v, err := a.videojuegos.Crear(in.Nombre, in.Genero, in.Descripcion)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(VideojuegoDTO{v.ID(), v.Nombre(), v.Genero(), v.Descripcion()})
}

// ---------- Canales ----------

type CanalDTO struct {
	ID          int    `json:"id"`
	IDUsuario   int    `json:"id_usuario"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Estado      string `json:"estado"`
}

func (a *API) listarCanales(w http.ResponseWriter, r *http.Request) {
	lista, err := a.canales.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []CanalDTO{}
	for _, c := range lista {
		out = append(out, CanalDTO{c.ID(), c.IDUsuario(), c.Nombre(), c.Descripcion(), c.Estado()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *API) crearCanal(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDUsuario   int    `json:"id_usuario"`
		Nombre      string `json:"nombre"`
		Descripcion string `json:"descripcion"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	c, err := a.canales.Crear(in.IDUsuario, in.Nombre, in.Descripcion)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CanalDTO{c.ID(), c.IDUsuario(), c.Nombre(), c.Descripcion(), c.Estado()})
}

// ---------- Transmisiones ----------

type TransmisionDTO struct {
	ID           int    `json:"id"`
	IDCanal      int    `json:"id_canal"`
	IDVideojuego int    `json:"id_videojuego"`
	Titulo       string `json:"titulo"`
	Estado       string `json:"estado"`
	Fecha        string `json:"fecha"`
}

func (a *API) listarTransmisiones(w http.ResponseWriter, r *http.Request) {
	lista, err := a.transmisiones.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []TransmisionDTO{}
	for _, t := range lista {
		out = append(out, TransmisionDTO{t.ID(), t.IDCanal(), t.IDVideojuego(), t.Titulo(), t.Estado(), t.Fecha()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *API) programarTransmision(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDCanal      int    `json:"id_canal"`
		IDVideojuego int    `json:"id_videojuego"`
		Titulo       string `json:"titulo"`
		Fecha        string `json:"fecha"` // formato AAAA-MM-DD
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	t, err := a.transmisiones.Programar(in.IDCanal, in.IDVideojuego, in.Titulo, in.Fecha)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(TransmisionDTO{t.ID(), t.IDCanal(), t.IDVideojuego(), t.Titulo(), t.Estado(), t.Fecha()})
}

// ---------- Seguimientos ----------

type SeguimientoDTO struct {
	ID        int    `json:"id"`
	IDUsuario int    `json:"id_usuario"`
	IDCanal   int    `json:"id_canal"`
	Fecha     string `json:"fecha"`
}

func (a *API) seguirCanal(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDUsuario int `json:"id_usuario"`
		IDCanal   int `json:"id_canal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if err := a.seguimientos.Seguir(in.IDUsuario, in.IDCanal); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "ahora sigues el canal"})
}

func (a *API) listarSeguimientos(w http.ResponseWriter, r *http.Request) {
	lista, err := a.seguimientos.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []SeguimientoDTO{}
	for _, sg := range lista {
		out = append(out, SeguimientoDTO{sg.ID(), sg.IDUsuario(), sg.IDCanal(), sg.Fecha()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *API) seguimientosDeUsuario(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID de usuario inválido", http.StatusBadRequest)
		return
	}
	lista, err := a.seguimientos.ListarPorUsuario(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := []SeguimientoDTO{}
	for _, sg := range lista {
		out = append(out, SeguimientoDTO{sg.ID(), sg.IDUsuario(), sg.IDCanal(), sg.Fecha()})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// ---------- Página de inicio ----------

// ---------- DELETE por ID ----------

// eliminarPorID evita repetir código: lee el {id} de la URL y llama a la función de borrado.
func eliminarPorID(eliminar func(id int) error, mensaje string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		if err := eliminar(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"mensaje": mensaje})
	}
}

// ---------- Servicios extra: PUT, PATCH y DELETE ----------

// PUT /usuarios/{id}: edita nombre y correo de un usuario.
func (a *API) actualizarUsuario(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	var in struct {
		Nombre string `json:"nombre"`
		Correo string `json:"correo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if err := a.usuarios.Actualizar(id, in.Nombre, in.Correo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "usuario actualizado"})
}

// PATCH /canales/{id}/estado: activa o suspende un canal.
func (a *API) cambiarEstadoCanal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	var in struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if err := a.canales.CambiarEstado(id, in.Estado); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "estado del canal actualizado"})
}

// DELETE /seguimientos: un usuario deja de seguir un canal.
func (a *API) dejarDeSeguir(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDUsuario int `json:"id_usuario"`
		IDCanal   int `json:"id_canal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if err := a.seguimientos.DejarDeSeguir(in.IDUsuario, in.IDCanal); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "dejaste de seguir el canal"})
}

func (a *API) inicio(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<h1>VELZINGER - Sistema de gestión de streaming de videojuegos</h1>
<p>Haz clic para ver cada servicio (GET):</p>
<ul>
<li><a href="/usuarios">/usuarios</a></li>
<li><a href="/videojuegos">/videojuegos</a></li>
<li><a href="/canales">/canales</a></li>
<li><a href="/transmisiones">/transmisiones</a></li>
<li><a href="/seguimientos">/seguimientos</a></li>
</ul>
<p>Los servicios POST (crear) se prueban con Postman o PowerShell.</p>`))
}

// ---------- Rutas ----------

func (a *API) Rutas() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", a.inicio)
	m.HandleFunc("GET /usuarios", a.listarUsuarios)
	m.HandleFunc("POST /usuarios", a.crearUsuario)
	m.HandleFunc("PUT /usuarios/{id}", a.actualizarUsuario)
	m.HandleFunc("DELETE /usuarios/{id}", eliminarPorID(a.usuarios.Eliminar, "usuario eliminado"))
	m.HandleFunc("GET /videojuegos", a.listarVideojuegos)
	m.HandleFunc("POST /videojuegos", a.crearVideojuego)
	m.HandleFunc("DELETE /videojuegos/{id}", eliminarPorID(a.videojuegos.Eliminar, "videojuego eliminado"))
	m.HandleFunc("GET /canales", a.listarCanales)
	m.HandleFunc("POST /canales", a.crearCanal)
	m.HandleFunc("PATCH /canales/{id}/estado", a.cambiarEstadoCanal)
	m.HandleFunc("DELETE /canales/{id}", eliminarPorID(a.canales.Eliminar, "canal eliminado"))
	m.HandleFunc("GET /transmisiones", a.listarTransmisiones)
	m.HandleFunc("POST /transmisiones", a.programarTransmision)
	m.HandleFunc("DELETE /transmisiones/{id}", eliminarPorID(a.transmisiones.Eliminar, "transmisión eliminada"))
	m.HandleFunc("GET /seguimientos", a.listarSeguimientos)
	m.HandleFunc("POST /seguimientos", a.seguirCanal)
	m.HandleFunc("DELETE /seguimientos", a.dejarDeSeguir)
	m.HandleFunc("GET /usuarios/{id}/seguimientos", a.seguimientosDeUsuario)
	return m
}
