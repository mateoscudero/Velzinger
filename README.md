# VELZINGER – Sistema de Gestión de Streaming de Videojuegos

Sistema desarrollado en **Go** para gestionar usuarios, videojuegos, canales de streaming, transmisiones y seguimientos. El proyecto aplica principios de programación orientada a objetos, arquitectura por capas, persistencia con SQLite y servicios web mediante una API REST que intercambia información en formato JSON.

## Información del proyecto

- **Materia:** Programación Orientada a Objetos
- **Tema:** El impacto de las nuevas tecnologías en la sociedad: visualización del futuro
- **Fecha:** 13 de diciembre de 2026

### Integrantes

- Mateo Valentín Escudero Ramos
- John Alexander Cabrera Ludeña
- Nicole Angelina Sani Giordano
- Justin Enrique Velásquez Lino

## Objetivo

Aplicar los conocimientos del lenguaje Go y los principios de programación orientada a objetos mediante el desarrollo de un sistema de gestión de streaming de videojuegos. La aplicación permite administrar información, aplicar reglas de negocio, almacenar datos en SQLite y ofrecer funcionalidades mediante una API REST.

## Tecnologías utilizadas

- **Go:** lenguaje principal de programación.
- **SQLite:** almacenamiento persistente de la información.
- **net/http:** implementación del servidor y las rutas HTTP.
- **encoding/json:** serialización y deserialización de datos JSON.
- **testing:** desarrollo y ejecución de pruebas automatizadas.

## Arquitectura del proyecto

El proyecto está organizado por capas para separar las responsabilidades y facilitar su mantenimiento.

```text
VELZINGER/
│
├── cmd/
│   └── velzinger/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── canal.go
│   │   ├── errores.go
│   │   ├── seguimiento.go
│   │   ├── transmision.go
│   │   ├── usuario.go
│   │   ├── videojuego.go
│   │   └── pruebasunitarias_test.go
│   │
│   ├── application/
│   │   ├── canal_service.go
│   │   ├── password.go
│   │   ├── seguimiento_service.go
│   │   ├── transmision_service.go
│   │   ├── usuario_service.go
│   │   └── videojuego_service.go
│   │
│   ├── infrastructure/
│   │   └── database/
│   │       ├── canal_repo.go
│   │       ├── database.go
│   │       ├── errores.go
│   │       ├── seguimiento_repo.go
│   │       ├── transmision_repo.go
│   │       ├── usuario_repo.go
│   │       ├── videojuego_repo.go
│   │       └── pruebasintegracion_test.go
│   │
│   ├── presentation/
│   │   ├── api/
│   │   │   └── api.go
│   │   ├── canal_menu.go
│   │   ├── consola.go
│   │   ├── menu.go
│   │   ├── seguimiento_menu.go
│   │   ├── transmision_menu.go
│   │   ├── usuario_menu.go
│   │   └── videojuego_menu.go
│   │
│   └── pruebas-de-aceptacion/
│       ├── concurrencia_test.go
│       └── pruebas_aceptacion_test.go
│
├── go.mod
├── go.sum
├── README.md
└── .gitignore
`````
`````

Sin esa línea de cierre, la sección "Responsabilidad de cada capa" y lo que sigue se ven como si fueran parte del dibujo de carpetas.

**3. Falta la visión del futuro.** El README solo la menciona en el tema (línea 8). Agrega esto al final:

`````markdown
## Visión del futuro

La visualización del futuro basada en las tecnologías del proyecto (Go, servicios web, JSON y SQLite)
se presenta en la presentación del proyecto.
`````

**Cómo comprobarlo:** después de subir, abre el README en GitHub y mira que las secciones tengan su formato normal, sin texto gris de código en medio.

`````
git add .
git commit -m "Corrijo formato del README"
git push
`````

Con eso el repositorio queda listo. Lo que falta entregar es la **presentación** y el **video**. Con el tiempo que queda, ¿te armo la presentación en PowerPoint ahora?
### Responsabilidad de cada capa

- **domain:** contiene las entidades, sus atributos, validaciones, reglas y errores del dominio.
- **application:** contiene los servicios y casos de uso que coordinan las operaciones del sistema.
- **infrastructure/database:** implementa la conexión con SQLite y las operaciones de persistencia.
- **presentation:** contiene la interfaz de consola.
- **presentation/api:** implementa las rutas HTTP y el intercambio de información mediante JSON.
- **pruebas-de-aceptacion:** contiene pruebas que verifican el funcionamiento del sistema desde la perspectiva de sus principales operaciones.

La aplicación de consola y la API utilizan los servicios de la capa de aplicación, evitando duplicar las reglas de negocio.

## Principios de programación orientada a objetos

En el desarrollo se aplican los siguientes principios:

- **Encapsulamiento:** los atributos de las entidades se mantienen protegidos y se controlan mediante métodos.
- **Abstracción:** se utilizan interfaces para separar las operaciones de negocio de los detalles de almacenamiento.
- **Modularidad:** el sistema se divide en paquetes con responsabilidades específicas.
- **Separación de responsabilidades:** cada capa cumple una función dentro de la aplicación.

## Funcionalidades principales

### Usuarios
- Registrar usuarios.
- Consultar usuarios.
- Editar información.
- Eliminar usuarios.
- Validar información y evitar correos duplicados.

### Videojuegos
- Registrar videojuegos.
- Consultar el catálogo.
- Eliminar videojuegos.

### Canales
- Crear canales asociados a usuarios.
- Consultar canales.
- Actualizar información.
- Cambiar el estado entre activo y suspendido.
- Eliminar canales.

### Transmisiones
- Programar transmisiones.
- Consultar transmisiones.
- Eliminar transmisiones.
- Aplicar reglas de negocio para su programación.

### Seguimientos
- Seguir canales.
- Consultar seguimientos.
- Eliminar seguimientos.
- Evitar seguimientos duplicados y que un usuario siga su propio canal.

## Instalación y ejecución

### Requisitos

- Tener instalado Go.
- Tener Git para clonar el repositorio.
- Contar con las dependencias del proyecto.

### Clonar el repositorio

```bash
git clone https://github.com/mateoscudero/Velzinger.git
cd Velzinger
```

### Descargar dependencias

```bash
go mod tidy
```

### Ejecutar la aplicación

Para iniciar el servidor:

```bash
go run ./cmd/velzinger
```

El servidor utiliza el puerto `8080`.

Para ejecutar la interfaz de consola:

```bash
go run ./cmd/velzinger consola
```

## API REST

La aplicación dispone de los siguientes endpoints:

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/usuarios` | Consultar usuarios |
| POST | `/usuarios` | Registrar usuario |
| PUT | `/usuarios/{id}` | Editar usuario |
| DELETE | `/usuarios/{id}` | Eliminar usuario |
| GET | `/videojuegos` | Consultar videojuegos |
| POST | `/videojuegos` | Registrar videojuego |
| DELETE | `/videojuegos/{id}` | Eliminar videojuego |
| GET | `/canales` | Consultar canales |
| POST | `/canales` | Registrar canal |
| PATCH | `/canales/{id}/estado` | Cambiar estado del canal |
| DELETE | `/canales/{id}` | Eliminar canal |
| GET | `/transmisiones` | Consultar transmisiones |
| POST | `/transmisiones` | Programar transmisión |
| DELETE | `/transmisiones/{id}` | Eliminar transmisión |
| GET | `/seguimientos` | Consultar seguimientos |
| POST | `/seguimientos` | Registrar seguimiento |
| DELETE | `/seguimientos` | Eliminar seguimiento |
| GET | `/usuarios/{id}/seguimientos` | Consultar seguimientos de un usuario |

## Pruebas automatizadas

El proyecto incluye diferentes niveles de pruebas para verificar el comportamiento de sus componentes.

### 1. Pruebas unitarias

Ubicación:

```text
internal/domain/pruebasunitarias_test.go
```

Verifican el comportamiento de las entidades y sus reglas de negocio, incluyendo usuarios, videojuegos, canales, transmisiones y seguimientos.

### 2. Pruebas de integración

Ubicación:

```text
```internal/infrastructure/database/pruebasintegracion_test.go

Comprueban la interacción entre los componentes del sistema y la base de datos SQLite, verificando operaciones de persistencia.

### 3. Pruebas de aceptación

Ubicación:

```text
internal/pruebas-de-aceptacion/pruebas_aceptacion_test.go
```

Verifican flujos principales de funcionamiento y reglas de negocio del sistema.

### 4. Pruebas de concurrencia

Ubicación:

```text
internal/pruebas-de-aceptacion/concurrencia_test.go
```

Comprueban el comportamiento del registro de usuarios ante solicitudes concurrentes. Se prueban registros simultáneos con correos diferentes y el intento de registrar varias veces un mismo correo.

### Ejecutar las pruebas

Para ejecutar todas las pruebas:

```bash
go test ./... -v
```

Para ejecutar las pruebas de concurrencia:

```bash
go test ./internal/pruebas-de-aceptacion -run Concurrentes -v
```

Para ejecutar las pruebas con el detector de condiciones de carrera:

```bash
go test -race ./internal/pruebas-de-aceptacion -v
```

En Windows, la opción `-race` requiere un compilador C compatible y CGO habilitado. Si utilizas MSYS2 UCRT64, puedes configurar temporalmente PowerShell así:

```powershell
$env:Path = "C:\msys64\ucrt64\bin;" + $env:Path
$env:CGO_ENABLED = "1"
```

## Resultados de las pruebas

Durante el desarrollo se ejecutaron pruebas unitarias, de integración, de aceptación y de concurrencia.

Las pruebas implementadas permitieron comprobar las reglas de negocio, las operaciones con SQLite y el comportamiento del registro de usuarios ante operaciones simultáneas.

El detector de condiciones de carrera también se ejecutó mediante la opción `-race` de Go.

## Consideraciones

La base de datos SQLite se utiliza para almacenar la información del sistema. Las operaciones de la aplicación se gestionan mediante los servicios de la capa de aplicación, que son utilizados tanto por la interfaz de consola como por la API REST.
