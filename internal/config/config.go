package config

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/go-sphere/confstore"
	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider"
	"github.com/go-sphere/confstore/provider/file"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database"
	"github.com/go-sphere/sphere-orm-layout/internal/server/api"
	"github.com/go-sphere/sphere-orm-layout/internal/server/docs"
	"github.com/go-sphere/sphere/log/zapx"
	"github.com/go-sphere/sphere/utils/secure"
)

var BuildVersion = "dev"

type Config struct {
	Log      zapx.Config     `json:"log" yaml:"log"`
	API      api.Config      `json:"api" yaml:"api"`
	Docs     docs.Config     `json:"docs" yaml:"docs"`
	Database database.Config `json:"database" yaml:"database"`
}

func NewEmptyConfig() *Config {
	return &Config{
		Log: zapx.Config{
			File: zapx.FileConfig{
				FileName:   "./var/log/sphere.log",
				MaxSize:    10,
				MaxBackups: 10,
				MaxAge:     10,
			},
			Console: zapx.ConsoleConfig{},
			Level:   "info",
		},
		API: api.Config{
			JWT: secure.RandString(32),
			HTTP: api.HTTPConfig{
				Address: "0.0.0.0:8899",
			},
		},
		Docs: docs.Config{
			Address: "0.0.0.0:9999",
			Targets: docs.Targets{
				API: "http://localhost:8899",
			},
		},
		Database: database.Config{
			Location: "./var/db.sqlite3",
		},
	}
}

// NewConfig loads the JSON file at path. ${NAME} in it is replaced by the
// environment variable NAME; one that is not set is an error.
func NewConfig(path string) (*Config, error) {
	config, err := confstore.Load[Config](provider.NewExpandEnv(file.New(path)), codec.JsonCodec())
	if err != nil {
		return nil, err
	}
	if config.Log.Level == "" {
		config.Log.Level = "info"
	}
	if config.API.JWT == "" {
		return nil, fmt.Errorf("api jwt must be non-empty")
	}
	if err := config.API.HTTP.Validate(); err != nil {
		return nil, fmt.Errorf("api http: %w", err)
	}
	return config, nil
}

// CheckUnknownFields returns an error that names a key in the JSON file at path
// which Config does not have, such as a misspelled one. NewConfig ignores such
// keys, so that a file with keys of an older version still loads.
func CheckUnknownFields(path string) error {
	strict := codec.NewCodec(json.Marshal, func(data []byte, val any) error {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		return decoder.Decode(val)
	})
	_, err := confstore.Load[Config](provider.NewExpandEnv(file.New(path)), strict)
	return err
}
