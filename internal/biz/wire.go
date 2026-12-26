package biz

import (
	"github.com/go-sphere/sphere-orm-layout/internal/biz/task"
	wire "github.com/wireinject/silk"
)

var ProviderSet = wire.NewSet(
	task.NewDbInit,
)
