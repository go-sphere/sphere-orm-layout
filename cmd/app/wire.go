//go:build wireinject

package main

import (
	"github.com/go-sphere/sphere-orm-layout/internal"
	"github.com/go-sphere/sphere-orm-layout/internal/config"
	"github.com/go-sphere/sphere/core/boot"
	wire "github.com/wireinject/silk"
)

func NewApplication(conf *config.Config) (*boot.Application, error) {
	wire.Build(internal.ProviderSet, wire.NewSet(newApplication))
	return &boot.Application{}, nil
}
