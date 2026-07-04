package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var migrationFileRe = regexp.MustCompile(`^(\d+)_.+\.up\.sql$`)

type pendingMigration struct {
	version int
	path    string
}

func RunMigrations(dsn string, migrationsDir string) error {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("ping db for migrations: %w", err)
	}

	if err := ensureSchemaMigrations(ctx, conn); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	applied, err := getAppliedMigrations(ctx, conn)
	if err != nil {
		return fmt.Errorf("read applied migrations: %w", err)
	}

	pending, err := pendingMigrations(migrationsDir, applied)
	if err != nil {
		return err
	}

	for _, m := range pending {
		if err := applyMigration(ctx, conn, m); err != nil {
			return fmt.Errorf("apply migration %d: %w", m.version, err)
		}
	}

	return nil
}

func pendingMigrations(migrationsDir string, applied map[int]bool) ([]pendingMigration, error) {
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %s: %w", migrationsDir, err)
	}

	var pending []pendingMigration
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		match := migrationFileRe.FindStringSubmatch(f.Name())
		if match == nil {
			continue
		}
		version := parseMigrationVersion(match[1])
		if applied[version] {
			continue
		}
		pending = append(pending, pendingMigration{
			version: version,
			path:    filepath.Join(migrationsDir, f.Name()),
		})
	}

	sort.Slice(pending, func(i, j int) bool {
		return pending[i].version < pending[j].version
	})

	return pending, nil
}

func parseMigrationVersion(version string) int {
	n := 0
	for _, ch := range version {
		n = n*10 + int(ch-'0')
	}
	return n
}

func ensureSchemaMigrations(ctx context.Context, conn *sql.DB) error {
	_, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	return err
}

func getAppliedMigrations(ctx context.Context, conn *sql.DB) (map[int]bool, error) {
	rows, err := conn.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func applyMigration(ctx context.Context, conn *sql.DB, m pendingMigration) error {
	content, err := os.ReadFile(m.path)
	if err != nil {
		return fmt.Errorf("read %s: %w", m.path, err)
	}

	stmts := splitStatements(string(content))

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	for _, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			tx.Rollback()
			return fmt.Errorf("exec statement: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, m.version); err != nil {
		tx.Rollback()
		return fmt.Errorf("record migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	return nil
}

func splitStatements(sqlText string) []string {
	var stmts []string
	var buf strings.Builder
	inSingleQuote := false
	inDollarQuote := false
	dollarTag := ""

	runes := []rune(sqlText)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		if inDollarQuote {
			buf.WriteRune(ch)
			if ch == '$' {
				if dollarTag == "" {
					// Empty tag: closing is also $$
					if i+1 < len(runes) && runes[i+1] == '$' {
						buf.WriteRune('$')
						i++
						inDollarQuote = false
						dollarTag = ""
					}
				} else {
					tagEnd := strings.Index(string(runes[i+1:]), dollarTag)
					if tagEnd >= 0 {
						buf.WriteString(dollarTag)
						buf.WriteRune('$')
						i += tagEnd + len(dollarTag)
						inDollarQuote = false
						dollarTag = ""
					}
				}
			}
			continue
		}

		if ch == '\'' {
			inSingleQuote = !inSingleQuote
			buf.WriteRune(ch)
			continue
		}

		if inSingleQuote {
			buf.WriteRune(ch)
			continue
		}

		if ch == '$' {
			tagStart := i + 1
			tagEnd := strings.Index(string(runes[tagStart:]), "$")
			if tagEnd >= 0 {
				tag := string(runes[tagStart : tagStart+tagEnd])
				if isValidDollarTag(tag) {
					dollarTag = tag
					inDollarQuote = true
					buf.WriteString("$" + tag + "$")
					i = tagStart + tagEnd
					continue
				}
			}
		}

		if ch == ';' {
			stmts = append(stmts, buf.String())
			buf.Reset()
			continue
		}

		buf.WriteRune(ch)
	}

	if strings.TrimSpace(buf.String()) != "" {
		stmts = append(stmts, buf.String())
	}

	return stmts
}

func isValidDollarTag(tag string) bool {
	for _, ch := range tag {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}
	return true
}
