package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // driver de SQLite (único paquete de terceros)
)

// Connect abre la base de datos, activa las claves foráneas y crea las tablas.
func Connect() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "velzinger.db")
	if err != nil {
		return nil, fmt.Errorf("error al abrir la base de datos: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("error al conectar con SQLite: %w", err)
	}

	// SQLite aplica PRAGMA foreign_keys solo a la conexión donde se ejecuta;
	// con una sola conexión las claves foráneas siempre quedan activas.
	db.SetMaxOpenConns(1)

	// SQLite no aplica claves foráneas a menos que se activen.
	if _, err = db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, err
	}

	if err := CreateTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS usuarios (
		id_usuario INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		correo TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		rol TEXT NOT NULL DEFAULT 'usuario'
	);

	CREATE TABLE IF NOT EXISTS videojuegos (
		id_videojuego INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		genero TEXT,
		descripcion TEXT
	);

	CREATE TABLE IF NOT EXISTS canales (
		id_canal INTEGER PRIMARY KEY AUTOINCREMENT,
		id_usuario INTEGER NOT NULL,
		nombre TEXT NOT NULL,
		descripcion TEXT,
		estado TEXT NOT NULL DEFAULT 'activo',
		FOREIGN KEY (id_usuario) REFERENCES usuarios(id_usuario)
	);

	CREATE TABLE IF NOT EXISTS transmisiones (
		id_transmision INTEGER PRIMARY KEY AUTOINCREMENT,
		id_canal INTEGER NOT NULL,
		id_videojuego INTEGER NOT NULL,
		titulo TEXT NOT NULL,
		estado TEXT NOT NULL DEFAULT 'programada',
		fecha TEXT,
		FOREIGN KEY (id_canal) REFERENCES canales(id_canal),
		FOREIGN KEY (id_videojuego) REFERENCES videojuegos(id_videojuego)
	);

	CREATE TABLE IF NOT EXISTS seguimientos (
		id_seguimiento INTEGER PRIMARY KEY AUTOINCREMENT,
		id_usuario INTEGER NOT NULL,
		id_canal INTEGER NOT NULL,
		fecha_seguimiento TEXT,
		FOREIGN KEY (id_usuario) REFERENCES usuarios(id_usuario),
		FOREIGN KEY (id_canal) REFERENCES canales(id_canal),
		UNIQUE(id_usuario, id_canal)
	);
	`

	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("error al crear las tablas: %w", err)
	}
	return nil
}
