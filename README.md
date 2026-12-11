# EVALUACIÓN EN CONTACTO CON EL DOCENTE 
# El impacto de las nuevas tecnologías en la sociedad: visualización del futuro

---

### Integrantes

- Mateo Valentín Escudero Ramos
- John Alexander Cabrera Ludeña
- Nicole Angelina Sani Giordano
- Justin Enrique Velásquez Lino

### Materia

Programación Orientada a Objetos


## Objetivo del programa

Gestionar una plataforma de streaming de videojuegos: usuarios, videojuegos, canales,
transmisiones y seguimientos. El sistema se puede usar de dos formas:

- Como **servicios web (REST)** que responden en formato **JSON**.
- Como **menú por consola**.

Ambas formas usan la misma base de datos y las mismas reglas de negocio.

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

| # | Método | Ruta | Función |
|---|---|---|---|
| 1 | GET | `/usuarios` | Listar usuarios |
| 2 | POST | `/usuarios` | Registrar un usuario |
| 3 | GET | `/videojuegos` | Listar videojuegos |
| 4 | POST | `/videojuegos` | Crear un videojuego |
| 5 | GET | `/canales` | Listar canales |
| 6 | POST | `/canales` | Crear un canal |
| 7 | GET | `/transmisiones` | Listar transmisiones |
| 8 | POST | `/transmisiones` | Programar una transmisión |
| 9 | GET | `/seguimientos` | Listar todos los seguimientos |
| 10 | POST | `/seguimientos` | Seguir un canal |
| 11 | GET | `/usuarios/{id}/seguimientos` | Canales que sigue un usuario |

La página de inicio (`GET /`) muestra enlaces a los servicios de consulta.

### Ejemplos de uso (PowerShell)

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/usuarios -ContentType "application/json" -Body '{"nombre":"Ana","correo":"ana@correo.com","password":"123456"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/videojuegos -ContentType "application/json" -Body '{"nombre":"Zelda","genero":"Aventura","descripcion":"Clasico de Nintendo"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/canales -ContentType "application/json" -Body '{"id_usuario":1,"nombre":"Mateo Gamer","descripcion":"Juegos retro"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/transmisiones -ContentType "application/json" -Body '{"id_canal":1,"id_videojuego":1,"titulo":"Primer directo","fecha":"2026-12-20"}'

Invoke-RestMethod -Method Post -Uri http://localhost:8080/seguimientos -ContentType "application/json" -Body '{"id_usuario":3,"id_canal":1}'
```

### Ejemplo de respuesta

`GET /canales`

```json
[{"id":1,"id_usuario":1,"nombre":"Mateogaming","descripcion":"Canal de videojuegos","estado":"activo"}]
```

Cuando hay un error, el servicio responde con un código HTTP 400 y el mensaje en texto.

## Visión del futuro