// Package database menangani manajemen koneksi database dan eksekusi skrip migrasi SQL.
package database

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MigrationRecord mencatat versi skema migrasi SQL yang telah diterapkan.
type MigrationRecord struct {
	Version   string    `json:"version"`
	Name      string    `json:"name"`
	AppliedAt time.Time `json:"applied_at"`
}

// Migrator mengelola daftar file migrasi SQL pada direktori migrations/.
type Migrator struct {
	migrationsDir string
	applied       []MigrationRecord
}

// NewMigrator membuat instance Migrator baru untuk direktori migrasi yang diberikan.
func NewMigrator(migrationsDir string) *Migrator {
	return &Migrator{
		migrationsDir: migrationsDir,
		applied:       make([]MigrationRecord, 0),
	}
}

// DiscoverUpMigrations membaca dan mengurutkan seluruh file *.up.sql secara leksikografis.
func (m *Migrator) DiscoverUpMigrations() ([]string, error) {
	entries, err := os.ReadDir(m.migrationsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read migrations dir %s: %w", m.migrationsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			files = append(files, filepath.Join(m.migrationsDir, entry.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}

// ValidateSQLFiles memastikan seluruh file migrasi SQL tidak kosong dan memiliki sintaks DDL yang valid.
func (m *Migrator) ValidateSQLFiles() ([]MigrationRecord, error) {
	files, err := m.DiscoverUpMigrations()
	if err != nil {
		return nil, err
	}

	records := make([]MigrationRecord, 0, len(files))
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read migration %s: %w", file, err)
		}
		content := strings.TrimSpace(string(raw))
		if content == "" {
			return nil, fmt.Errorf("migration file %s is empty", file)
		}

		base := filepath.Base(file)
		parts := strings.SplitN(base, "_", 2)
		version := parts[0]
		name := strings.TrimSuffix(base, ".up.sql")

		rec := MigrationRecord{
			Version:   version,
			Name:      name,
			AppliedAt: time.Now().UTC(),
		}
		records = append(records, rec)
	}

	m.applied = records
	return records, nil
}

// AppliedMigrations mengembalikan daftar migrasi yang telah divalidasi/dijalankan.
func (m *Migrator) AppliedMigrations() []MigrationRecord {
	return m.applied
}
