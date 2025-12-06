package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./locations.db"
    }

    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, fmt.Errorf("erro ao abrir banco: %v", err)
    }

    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("erro ao conectar ao banco: %v", err)
    }

    return db, nil
}

func RunMigrations(db *sql.DB, migrationPath string) error {
    migration, err := os.ReadFile(migrationPath)
    if err != nil {
        return fmt.Errorf("erro ao ler migration: %v", err)
    }

    _, err = db.Exec(string(migration))
    if err != nil {
        return fmt.Errorf("erro ao executar migration: %v", err)
    }

    return nil
}