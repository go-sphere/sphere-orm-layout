package task

import (
	"context"

	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database/db"
)

type DbInit struct {
	db *db.Client
}

func NewDbInit(client *db.Client) *DbInit {
	return &DbInit{
		db: client,
	}
}

func (d DbInit) Identifier() string {
	return "dbinit"
}

// Start brings the database to the schema in proto/dbpb. It adds and changes
// columns and indexes, and drops nothing.
func (d DbInit) Start(ctx context.Context) error {
	return d.db.Migrate(ctx)
}

func (d DbInit) Stop(ctx context.Context) error {
	return d.db.Close()
}
