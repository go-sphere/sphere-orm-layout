package biz

import (
	"github.com/go-sphere/sphere-bun-layout/internal/biz/task"
	wire "github.com/wireinject/silk"
)

var ProviderSet = wire.NewSet(
	task.NewDbInit,
)
