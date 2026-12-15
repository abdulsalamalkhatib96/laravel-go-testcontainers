//go:build integration

package basic

import (
	"database/sql"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"testing"
)

func TestPostgres(t *testing.T) {
	f := tc.Require(t.Context(), t, tc.Spec{Service: tc.Postgres})
	pool, err := sql.Open("postgres", f.DSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	var n int
	if err = pool.QueryRowContext(t.Context(), "SELECT 42").Scan(&n); err != nil || n != 42 {
		t.Fatal("unexpected query result", err)
	}
}
