package migrations

import (
	"embed"
	"errors"
	"fmt"

	"github.com/ahmad-ping-me/starterkit-gin-dat/internal/adapters/database"
	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/logger"
	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// sqlFiles embeds the versioned SQL migration files into the binary so the
// app can migrate regardless of its working directory (e.g. in the slim
// production image, which only ships the binary). Each schema change must be
// added as a new {version}_{name}.up.sql/.down.sql pair in sql/; see
// sql/README.md for the workflow.
//
//go:embed sql/*.sql
var sqlFiles embed.FS

// Migrate applies all pending versioned SQL migrations using golang-migrate.
//
// It reuses the already-open GORM connection instead of dialing a second one.
// Unlike GORM AutoMigrate, this is versioned (schema_migrations table),
// lock-protected (safe under concurrent instance startup), and supports
// rollback via the paired .down.sql files.
//
// Callers must treat a non-nil error as fatal: starting the server against a
// database that failed to migrate risks serving requests against a schema
// missing columns/tables the app code depends on.
func Migrate() error {
	sqlDB, err := database.DB.DB()
	if err != nil {
		return fmt.Errorf("get underlying sql.DB: %w", err)
	}

	driver, err := migratepostgres.WithInstance(sqlDB, &migratepostgres.Config{})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}

	source, err := iofs.New(sqlFiles, "sql")
	if err != nil {
		return fmt.Errorf("load embedded migrations: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return fmt.Errorf("initialize migrator: %w", err)
	}

	logger.Infof("Starting database migrations...")

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	logger.Infof("Database migrations completed successfully")
	return nil
}
