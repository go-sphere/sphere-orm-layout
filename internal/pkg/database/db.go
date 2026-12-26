package database

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-sphere/protent/ent/dialect"
	"github.com/go-sphere/protent/ent/dialect/sql"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database/db"
	"github.com/go-sphere/sphere/infra/sqlite"
)

func init() {
	// The migration needs foreign keys, which this driver turns on.
	sqlite.Register(dialect.SQLite)
}

type Config struct {
	Location string `json:"location" yaml:"location"`
}

// NewDatabase opens the database. The tables are created by task.DbInit.
func NewDatabase(conf Config) (*db.Client, error) {
	if err := ensureSQLiteDir(conf.Location); err != nil {
		return nil, err
	}
	drv, err := sql.Open(dialect.SQLite, conf.Location)
	if err != nil {
		return nil, err
	}
	return db.NewClient(drv), nil
}

func ensureSQLiteDir(dsn string) error {
	pathPart, queryPart, _ := strings.Cut(dsn, "?")
	if query, err := url.ParseQuery(queryPart); err == nil && query.Get("mode") == "memory" {
		return nil
	}
	pathPart = strings.TrimPrefix(pathPart, "file:")
	if strings.HasPrefix(pathPart, "//localhost/") {
		pathPart = strings.TrimPrefix(pathPart, "//localhost")
	}
	if pathPart == "" || pathPart == ":memory:" {
		return nil
	}
	cleanPath := filepath.Clean(pathPart)
	dir := filepath.Dir(cleanPath)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
