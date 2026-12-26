package service

import (
	"github.com/go-sphere/sphere-orm-layout/internal/service/api"
	wire "github.com/wireinject/silk"
)

var ProviderSet = wire.NewSet(
	api.NewService,
)
