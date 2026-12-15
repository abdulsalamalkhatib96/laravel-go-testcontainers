//go:build integration

package example

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	adapter "github.com/abdulsalamalkhatib96/laravel-go-testcontainers/laravel"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"testing"
)

func TestCreateOrder(t *testing.T) {
	f := tc.Require(t.Context(), t, tc.Spec{Service: tc.Postgres})
	opts, err := adapter.NewTestOptions(f)
	if err != nil {
		t.Fatal(err)
	}
	var key [32]byte
	rand.Read(key[:])
	app := laravel.Options{
		Env:     config.NewEnv(map[string]string{"APP_ENV": "testing", "APP_KEY": "base64:" + base64.StdEncoding.EncodeToString(key[:]), "CACHE_STORE": "memory", "SESSION_DRIVER": "memory", "QUEUE_CONNECTION": "sync"}),
		Drivers: []db.Driver{postgres.Driver},
		Migrations: []db.Migration{{Name: "2026_12_15_120000_create_orders", Run: func(ctx context.Context) error {
			return db.From(ctx).Schema().Create(ctx, "orders", func(b *db.Blueprint) { b.ID(); b.String("sku").Unique() })
		}}},
		Routes: laravel.Routes{API: func(r *routing.Router, _ *config.Config) {
			r.Post("/orders", func(req *web.Request) *web.Response {
				var order struct {
					SKU string `json:"sku"`
				}
				if err := req.BindInto(&order); err != nil {
					return web.Fail(err)
				}
				if err := db.Table("orders").Insert(req.Context(), db.Values{"sku": order.SKU}); err != nil {
					return web.Fail(err)
				}
				return web.NoContent()
			})
		}},
	}
	client := laraveltest.New(t, app, append(opts, laraveltest.RefreshDatabase)...)
	client.PostJSON("/api/orders", map[string]any{"sku": "SKU-1"}).AssertNoContent()
	client.AssertDatabaseHas("orders", db.Values{"sku": "SKU-1"})
}
