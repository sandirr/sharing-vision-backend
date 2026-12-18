package main

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// openDatabase membuat database bila belum ada, menjalankan migrasi,
// lalu mengembalikan koneksi yang siap dipakai.
func openDatabase(name string) (*sql.DB, error) {
	if err := createDatabase(name); err != nil {
		return nil, fmt.Errorf("membuat database: %w", err)
	}
	if err := runMigrations(name); err != nil {
		return nil, fmt.Errorf("menjalankan migrasi: %w", err)
	}
	return connect(name)
}

func connect(name string) (*sql.DB, error) {
	config := mysql.NewConfig()
	config.Net = "tcp"
	config.Addr = env("DB_HOST", "127.0.0.1") + ":" + env("DB_PORT", "3306")
	config.User = env("DB_USER", "root")
	config.Passwd = env("DB_PASSWORD", "article")
	config.DBName = name
	config.Timeout = 5 * time.Second
	// UPDATE tanpa perubahan isi tetap dihitung 1 baris, jadi tidak dikira "tidak ditemukan".
	config.ClientFoundRows = true

	connector, err := mysql.NewConnector(config)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(connector), nil
}

func createDatabase(name string) error {
	server, err := connect("")
	if err != nil {
		return err
	}
	defer server.Close()

	quoted := "`" + strings.ReplaceAll(name, "`", "``") + "`"
	_, err = server.Exec("CREATE DATABASE IF NOT EXISTS " + quoted + " CHARACTER SET utf8mb4")
	return err
}

func runMigrations(name string) error {
	// Koneksi terpisah, karena migrate menutup koneksinya sendiri setelah selesai.
	db, err := connect(name)
	if err != nil {
		return err
	}
	defer db.Close()

	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	target, err := migratemysql.WithInstance(db, &migratemysql.Config{})
	if err != nil {
		return err
	}
	migration, err := migrate.NewWithInstance("iofs", source, name, target)
	if err != nil {
		return err
	}
	defer migration.Close()

	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
