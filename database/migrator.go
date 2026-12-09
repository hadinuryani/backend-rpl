package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"
	"path"
	"sort"
	"strings"

	"github.com/go-sql-driver/mysql"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// AutoMigrate runs all pending *.up.sql migrations against the database.
func AutoMigrate(db *sql.DB) error {
	// Ensure migration tracking table exists
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Fetch already executed migrations
	rows, err := db.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("failed to read schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var ver string
		if err := rows.Scan(&ver); err != nil {
			return fmt.Errorf("failed to scan migration version: %w", err)
		}
		applied[ver] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error reading migration rows: %w", err)
	}

	// Read migration files from embedded filesystem
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var upFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			upFiles = append(upFiles, entry.Name())
		}
	}
	sort.Strings(upFiles)

	var appliedCount int
	for _, file := range upFiles {
		version := strings.TrimSuffix(file, ".up.sql")
		if applied[version] {
			continue
		}

		filePath := path.Join("migrations", file)
		contentBytes, err := migrationFS.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		statements := splitSQLStatements(string(contentBytes))
		for _, stmt := range statements {
			if _, err := db.Exec(stmt); err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && (mysqlErr.Number == 1061 || mysqlErr.Number == 1060 || mysqlErr.Number == 3940 || mysqlErr.Number == 3822) {
					// Duplicate key/column/check constraint name or missing check constraint: safe to skip
					log.Printf("Notice [%s]: %s (skipping)", file, mysqlErr.Message)
					continue
				}
				return fmt.Errorf("failed to execute migration %s: %w\nStatement: %s", file, err, stmt)
			}
		}

		// Record migration as applied
		_, err = db.Exec("INSERT INTO schema_migrations (version, applied_at) VALUES (?, NOW())", version)
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %w", version, err)
		}

		log.Printf("Applied migration: %s", file)
		appliedCount++
	}

	if appliedCount == 0 {
		log.Println("Database schema is up to date (no new migrations)")
	} else {
		log.Printf("Successfully applied %d migration(s)", appliedCount)
	}

	return nil
}

// RollbackLast rolls back the single most recently applied migration.
func RollbackLast(db *sql.DB) error {
	var lastVersion string
	err := db.QueryRow("SELECT version FROM schema_migrations ORDER BY applied_at DESC, version DESC LIMIT 1").Scan(&lastVersion)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No migrations to rollback")
			return nil
		}
		return fmt.Errorf("failed to find last migration: %w", err)
	}

	downFileName := fmt.Sprintf("%s.down.sql", lastVersion)
	filePath := path.Join("migrations", downFileName)
	contentBytes, err := migrationFS.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read rollback file %s: %w", downFileName, err)
	}

	statements := splitSQLStatements(string(contentBytes))
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			var mysqlErr *mysql.MySQLError
			if errors.As(err, &mysqlErr) && (mysqlErr.Number == 1051 || mysqlErr.Number == 1091) {
				continue
			}
			return fmt.Errorf("failed executing rollback for %s: %w\nStatement: %s", lastVersion, err, stmt)
		}
	}

	// Delete from schema_migrations
	_, err = db.Exec("DELETE FROM schema_migrations WHERE version = ?", lastVersion)
	if err != nil {
		return fmt.Errorf("failed removing record from schema_migrations: %w", err)
	}

	log.Printf("Successfully rolled back migration: %s", downFileName)
	return nil
}

// MigrationStatus represents status of a single migration file.
type MigrationStatus struct {
	Version   string
	FileName  string
	Applied   bool
	AppliedAt string
}

// GetMigrationStatus checks the database for all available migrations and their applied state.
func GetMigrationStatus(db *sql.DB) ([]MigrationStatus, error) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure schema_migrations table: %w", err)
	}

	rows, err := db.Query("SELECT version, DATE_FORMAT(applied_at, '%Y-%m-%d %H:%i:%s') FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to query schema_migrations: %w", err)
	}
	defer rows.Close()

	appliedMap := make(map[string]string)
	for rows.Next() {
		var ver, appliedAt string
		if err := rows.Scan(&ver, &appliedAt); err == nil {
			appliedMap[ver] = appliedAt
		}
	}

	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded migrations: %w", err)
	}

	var statuses []MigrationStatus
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			version := strings.TrimSuffix(entry.Name(), ".up.sql")
			appliedAt, isApplied := appliedMap[version]
			statuses = append(statuses, MigrationStatus{
				Version:   version,
				FileName:  entry.Name(),
				Applied:   isApplied,
				AppliedAt: appliedAt,
			})
		}
	}

	sort.Slice(statuses, func(i, j int) bool {
		return statuses[i].Version < statuses[j].Version
	})

	return statuses, nil
}

// splitSQLStatements splits a multi-statement SQL script into individual executable statements.
// It removes full-line comments and trims whitespace around statements.
func splitSQLStatements(sqlScript string) []string {
	var cleanLines []string
	lines := strings.Split(sqlScript, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}

	rawScript := strings.Join(cleanLines, "\n")
	tokens := strings.Split(rawScript, ";")

	var statements []string
	for _, token := range tokens {
		stmt := strings.TrimSpace(token)
		if stmt != "" {
			statements = append(statements, stmt)
		}
	}

	return statements
}

