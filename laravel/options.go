// Package laravel bridges owned fixtures to the experimental Laravel Go test API.
package laravel

import (
	"errors"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"go.laravel.com/laraveltest"
)

// NewTestOptions overrides the default SQL and Redis endpoints before Config
// construction. Supply an unset Options.Config and a fresh test environment.
func NewTestOptions(fixtures ...*tc.Fixture) ([]laraveltest.Option, error) {
	vars := map[string]string{"DB_WRITE_URL": "", "DB_READ_HOSTS": "", "DB_CONNECTION": "", "LARAVEL_CLOUD": "false"}
	if len(fixtures) == 0 {
		return nil, errors.New("expected at least one fixture")
	}
	for _, f := range fixtures {
		if f == nil {
			return nil, errors.New("nil fixture")
		}
		var key string
		switch f.Service() {
		case tc.MySQL, tc.Postgres:
			key = "DATABASE_URL"
		case tc.Redis:
			key = "REDIS_URL"
		default:
			return nil, errors.New("use a named application variable for this service")
		}
		if _, exists := vars[key]; exists {
			return nil, errors.New("duplicate default connection")
		}
		vars[key] = f.URL()
	}
	return []laraveltest.Option{laraveltest.Env(vars)}, nil
}
