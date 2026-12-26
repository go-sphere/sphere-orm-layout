package pkg

import (
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database"
	wire "github.com/wireinject/silk"
)

var ProviderSet = wire.NewSet(
	wire.NewSet(
		database.NewDatabase,
	),
)
