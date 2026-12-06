# VELZINGER – Sistema de Gestión de Streaming

Aplicación de consola en Go (arquitectura por capas) con SQLite.

## Ejecutar
```bash
go mod tidy          # descarga modernc.org/sqlite y crea go.sum
go run ./cmd/velzinger
```
Si tenías un velzinger.db de una versión anterior, bórralo (la columna `fechas` ahora se llama `fecha`).

## Paquete externo
- modernc.org/sqlite: driver de SQLite en Go puro (sin CGO).
