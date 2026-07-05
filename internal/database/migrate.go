package database

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
)

// driverName — имя драйвера postgres. Используется в двух местах:
// 1. sql.Open — имя, под которым lib/pq регистрирует себя в database/sql.
// 2. migrate.NewWithInstance — идентификатор экземпляра БД внутри golang-migrate
//    (нужен для advisory lock; может быть любой строкой, но по конвенции — имя драйвера).
const driverName = "postgres"

// RunMigrations применяет все pending-миграции из migrationsFS к БД по dsn.
func RunMigrations(dsn string, migrationsFS fs.FS) error {
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()

	// sql.Open не устанавливает соединение — только парсит DSN.
	// Ping здесь даёт понятную ошибку "cannot connect" до того,
	// как migrate попытается выполнить SQL и упадёт с менее очевидным сообщением.
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping db for migrations: %w", err)
	}

	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}

	src, err := iofs.New(migrationsFS, ".")
	if err != nil {
		return fmt.Errorf("create migrations source: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, driverName, driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	// m.Close() зарегистрирован после db.Close(), поэтому сработает первым (LIFO).
	// Это важно: driver держит advisory lock в postgres; если db закрыть первым,
	// driver не сможет снять блокировку при ошибке — состояние БД окажется dirty.
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}
