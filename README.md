# VELZINGER – Sistema de Gestión de Streaming de Videojuegos

# Evaluación en Contacto con el Docente
## El impacto de las nuevas tecnologías en la sociedad: visualización del futuro

### Datos del grupo

- Mateo Valentín Escudero Ramos
- John Alexander Cabrera Ludeña
- Nicole Angelina Sani Giordano
- Justin Enrique Velásquez Lino

**Materia:** Programación Orientada a Objetos

**Fecha:** 13 de diciembre de 2026

---

## Objetivo del programa

Aprender a utilizar el lenguaje de programación Go mediante el desarrollo de un sistema de gestión
de streaming de videojuegos aplicando programación orientada a objetos, una base de datos SQLite
y servicios web que serializan la información en formato JSON.

**servicios web (REST)** que responden en formato **JSON**.
**menú por consola**.

Ambas formas usan la misma base de datos y reutilizan los mismos servicios con las reglas de negocio.

## Tecnologías

- Lenguaje **Go**
- Base de datos **SQLite** (`velzinger.db`, se crea sola al ejecutar)
- Servicios web con `net/http` y serialización **JSON** con `encoding/json`

## Arquitectura por capas

| Carpeta | Responsabilidad |
|---|---|
| `internal/domain` | Entidades con campos privados (encapsulación), validaciones y errores propios |
| `internal/application` | Servicios con las reglas de negocio; trabajan con interfaces de repositorio |
| `internal/infrastructure/database` | Repositorios SQLite |
| `internal/presentation` | Menú por consola |
| `internal/presentation/api` | Servicios web y estructuras JSON (DTO) |

El menú de consola y los servicios web son dos formas de presentar el sistema y llaman a los
mismos servicios de la capa de aplicación, por lo que las reglas de negocio no se duplican.

## Funcionalidades principales

- **Usuarios:** registro con contraseña protegida (nunca se muestra en el JSON), listado, edición y eliminación.
- **Videojuegos:** catálogo de juegos que se pueden transmitir.
- **Canales:** cada canal pertenece a un usuario y puede estar activo o suspendido.
- **Transmisiones:** se programan en un canal activo, con un videojuego y una fecha.
- **Seguimientos:** un usuario puede seguir canales de otros; no puede seguir el suyo ni seguir el mismo canal dos veces.

## Cómo ejecutarlo

```bash
# Servicios web (abrir http://localhost:8080)
go run ./cmd/velzinger

# Menú por consola
go run ./cmd/velzinger consola
```

## Servicios web (JSON)

El proyecto expone **18 servicios web** con los métodos HTTP `GET`, `POST`, `PUT`, `PATCH` y `DELETE`.

| # | Método | Ruta | Función |
|---|---|---|---|
| 1 | GET | `/usuarios` | Listar usuarios |
| 2 | POST | `/usuarios` | Registrar un usuario |
| 3 | PUT | `/usuarios/{id}` | Editar nombre y correo de un usuario |
| 4 | DELETE | `/usuarios/{id}` | Eliminar un usuario |
| 5 | GET | `/videojuegos` | Listar videojuegos |
| 6 | POST | `/videojuegos` | Crear un videojuego |
| 7 | DELETE | `/videojuegos/{id}` | Eliminar un videojuego |
| 8 | GET | `/canales` | Listar canales |
| 9 | POST | `/canales` | Crear un canal |
| 10 | PATCH | `/canales/{id}/estado` | Activar o suspender un canal |
| 11 | DELETE | `/canales/{id}` | Eliminar un canal |
| 12 | GET | `/transmisiones` | Listar transmisiones |
| 13 | POST | `/transmisiones` | Programar una transmisión |
| 14 | DELETE | `/transmisiones/{id}` | Eliminar una transmisión |
| 15 | GET | `/seguimientos` | Listar todos los seguimientos |
| 16 | POST | `/seguimientos` | Seguir un canal |
| 17 | DELETE | `/seguimientos` | Dejar de seguir un canal |
| 18 | GET | `/usuarios/{id}/seguimientos` | Canales que sigue un usuario |

La página de inicio (`GET /`) muestra enlaces a los servicios de consulta.

### Ejemplos de uso (PowerShell)

```powershell
# Crear datos (POST)
Invoke-RestMethod -Method Post -Uri http://localhost:8080/usuarios -ContentType "application/json" -Body '{"nombre":"Ana","correo":"ana@correo.com","password":"123456"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/videojuegos -ContentType "application/json" -Body '{"nombre":"Zelda","genero":"Aventura","descripcion":"Clasico de Nintendo"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/canales -ContentType "application/json" -Body '{"id_usuario":1,"nombre":"Mateo Gamer","descripcion":"Juegos retro"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/transmisiones -ContentType "application/json" -Body '{"id_canal":1,"id_videojuego":1,"titulo":"Primer directo","fecha":"2026-12-20"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/seguimientos -ContentType "application/json" -Body '{"id_usuario":3,"id_canal":1}'

# Editar (PUT)
Invoke-RestMethod -Method Put -Uri http://localhost:8080/usuarios/3 -ContentType "application/json" -Body '{"nombre":"Luis Mora","correo":"luismtr@gmail.com"}'

# Cambiar el estado de un canal (PATCH)
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/canales/1/estado -ContentType "application/json" -Body '{"estado":"suspendido"}'

# Eliminar (DELETE)
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/seguimientos -ContentType "application/json" -Body '{"id_usuario":3,"id_canal":1}'
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/videojuegos/3
```

### Ejemplo de respuesta

`GET /canales`

```json
[{"id":1,"id_usuario":1,"nombre":"Mateogaming","descripcion":"Canal de videojuegos","estado":"activo"}]
```

### Manejo de errores

Cuando los datos no son válidos (un correo incorrecto, un ID que no existe, seguir el propio canal),
el servicio responde con el código HTTP **400** y un mensaje explicativo.

## Visión del futuro

(Aquí va la explicación de la visualización del futuro.)