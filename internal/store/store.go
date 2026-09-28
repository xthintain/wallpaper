package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"wallpaper/internal/logx"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const slowQuery = 50 * time.Millisecond

type Store struct {
	db     *sql.DB
	logger *slog.Logger
}

func Open(ctx context.Context, dataDir string, logger *slog.Logger) (*Store, error) {
	path := filepath.Join(dataDir, "wallpaper.db")
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	store := &Store{db: db, logger: logger}
	if err := store.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	start := time.Now()
	err := s.db.PingContext(ctx)
	elapsed := time.Since(start)
	if elapsed > slowQuery {
		logx.WithModule(ctx, s.logger, "store").Warn("慢查询",
			"op", "ping",
			"duration_ms", elapsed.Milliseconds(),
		)
	}
	if err != nil {
		logx.WithModule(ctx, s.logger, "store").Error("数据库探测失败", "op", "ping", "err", err.Error())
	}
	return err
}

func (s *Store) migrate(ctx context.Context) error {
	start := time.Now()
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("创建迁移表: %w", err)
	}
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("读取迁移: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var exists int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, name).Scan(&exists); err != nil {
			return fmt.Errorf("查询迁移 %s: %w", name, err)
		}
		if exists > 0 {
			continue
		}
		body, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("读取迁移 %s: %w", name, err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("执行迁移 %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, name, time.Now().Format(time.RFC3339Nano)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("记录迁移 %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		logx.WithModule(ctx, s.logger, "store").Info("已应用迁移", "version", name)
	}
	logx.WithModule(ctx, s.logger, "store").Info("迁移完成", "duration_ms", time.Since(start).Milliseconds())
	return nil
}
