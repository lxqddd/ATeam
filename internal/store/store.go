package store

import (
	"database/sql"
	"embed"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(path string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path}
	query := u.Query()
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return err
	}

	names, err := migrationNames()
	if err != nil {
		return err
	}
	pending := false
	versions := make([]int, 0, len(names))
	for _, name := range names {
		version, err := migrationVersion(name)
		if err != nil {
			return err
		}
		versions = append(versions, version)
		var applied int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM schema_migrations WHERE version=?`, version,
		).Scan(&applied); err != nil {
			return err
		}
		if applied == 0 {
			pending = true
		}
	}
	current, err := SchemaVersion(db)
	if err != nil {
		return err
	}
	if pending && current > 0 {
		if err := backupDatabase(db, current); err != nil {
			return fmt.Errorf("backup database: %w", err)
		}
	}

	for _, name := range names {
		version, err := migrationVersion(name)
		if err != nil {
			return err
		}
		var applied int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=?`, version).Scan(&applied); err != nil {
			return err
		}
		if applied > 0 {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations(version, applied_at) VALUES (?, datetime('now'))`,
			version,
		); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func migrationNames() ([]string, error) {
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func migrationVersion(name string) (int, error) {
	version, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
	if err != nil {
		return 0, fmt.Errorf("invalid migration name %s: %w", name, err)
	}
	return version, nil
}

func SchemaVersion(db *sql.DB) (int, error) {
	var version int
	if err := db.QueryRow(
		`SELECT COALESCE(MAX(version),0) FROM schema_migrations`,
	).Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}

func backupDatabase(db *sql.DB, version int) error {
	path, err := databasePath(db)
	if err != nil {
		return err
	}
	if path == "" || strings.Contains(path, ":memory:") {
		return nil
	}
	if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return err
	}
	dest := fmt.Sprintf("%s.bak-%d", path, version)
	source, err := os.Open(path)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		os.Remove(dest)
		return err
	}
	if err := target.Close(); err != nil {
		os.Remove(dest)
		return err
	}
	return pruneBackups(path, 2)
}

func databasePath(db *sql.DB) (string, error) {
	rows, err := db.Query(`PRAGMA database_list`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var sequence int
		var name, file string
		if err := rows.Scan(&sequence, &name, &file); err != nil {
			return "", err
		}
		if name == "main" {
			return file, nil
		}
	}
	return "", rows.Err()
}

func pruneBackups(path string, keep int) error {
	matches, err := filepath.Glob(path + ".bak-*")
	if err != nil {
		return err
	}
	type backup struct {
		path    string
		version int
	}
	backups := make([]backup, 0, len(matches))
	for _, match := range matches {
		suffix := strings.TrimPrefix(filepath.Base(match), filepath.Base(path)+".bak-")
		version, err := strconv.Atoi(suffix)
		if err != nil {
			continue
		}
		backups = append(backups, backup{path: match, version: version})
	}
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].version > backups[j].version
	})
	for index := keep; index < len(backups); index++ {
		if err := os.Remove(backups[index].path); err != nil &&
			!os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
