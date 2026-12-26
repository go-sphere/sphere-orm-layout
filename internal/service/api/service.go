package api

import "github.com/go-sphere/sphere-orm-layout/internal/pkg/database/db"

// Service implements the demo AdminService on protent. It performs no
// authorization of its own and relies on the server in internal/server/api,
// which only verifies the JWT signature.
type Service struct {
	db *db.Client
}

func NewService(client *db.Client) *Service {
	return &Service{
		db: client,
	}
}
