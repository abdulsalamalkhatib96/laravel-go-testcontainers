// Package ecosystem tests a single consumer of the public modules.
package ecosystem

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"testing/fstest"

	ai "github.com/abdulsalamalkhatib96/laravel-go-ai"
	"github.com/abdulsalamalkhatib96/laravel-go-ai/aitest"
	chat "github.com/abdulsalamalkhatib96/laravel-go-ai/laravel"
	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	analytics "github.com/abdulsalamalkhatib96/laravel-go-clickhouse/laravel"
	kit "github.com/abdulsalamalkhatib96/laravel-go-grpc/grpc"
	rpc "github.com/abdulsalamalkhatib96/laravel-go-grpc/laravel"
	jwt "github.com/abdulsalamalkhatib96/laravel-go-jwt"
	guard "github.com/abdulsalamalkhatib96/laravel-go-jwt/laravel"
	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	lang "github.com/abdulsalamalkhatib96/laravel-go-localization/laravel"
	states "github.com/abdulsalamalkhatib96/laravel-go-model-states/laravel"
	mongo "github.com/abdulsalamalkhatib96/laravel-go-mongodb"
	mq "github.com/abdulsalamalkhatib96/laravel-go-queue-rabbitmq"
	settings "github.com/abdulsalamalkhatib96/laravel-go-settings"
	prefs "github.com/abdulsalamalkhatib96/laravel-go-settings/laravel"
	"github.com/abdulsalamalkhatib96/laravel-go-settings/repository/memory"
	sd "github.com/abdulsalamalkhatib96/laravel-go-soft-deletes"
	scoped "github.com/abdulsalamalkhatib96/laravel-go-soft-deletes/laravel"
	sqlserver "github.com/abdulsalamalkhatib96/laravel-go-sqlserver"
	sqlbridge "github.com/abdulsalamalkhatib96/laravel-go-sqlserver/laravel"
	telemetry "github.com/abdulsalamalkhatib96/laravel-go-telemetry"
	observe "github.com/abdulsalamalkhatib96/laravel-go-telemetry/laravel"
	"github.com/abdulsalamalkhatib96/laravel-go-telemetry/telemetrytest"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
	framework "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	sm "go.opentelemetry.io/otel/sdk/metric"
)

type user struct{ id string }

func (u user) AuthIdentifier() string    { return u.id }
func (u user) AuthPassword() string      { return "" }
func (u user) AuthRememberToken() string { return "" }
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func tokens(t *testing.T) (*jwt.Service, string) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	check(t, e)
	ring, e := jwt.NewKeyring("EdDSA", map[string]crypto.PublicKey{"test": pub})
	check(t, e)
	cfg := jwt.DefaultConfig("suite", "api")
	cfg.TrustProfileID = "suite"
	cfg.ActiveKID = "test"
	svc, e := jwt.New(cfg, jwt.WithKeys(ring), jwt.WithSigner(priv))
	check(t, e)
	token, _, e := svc.IssueAccess(t.Context(), "active")
	check(t, e)
	return svc, token
}

func TestApplication(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	t.Setenv("OTEL_SDK_DISABLED", "false")
	reader := sm.NewManualReader()
	tel, e := telemetry.New(t.Context(), telemetry.Config{Service: "suite", Metrics: "otlp", Logs: "none"}, telemetry.WithReader(reader))
	check(t, e)
	t.Cleanup(func() { check(t, tel.Shutdown(context.Background())) })
	svc, token := tokens(t)
	resolver := jwt.ResolverFunc[user](func(ctx context.Context, id string) (*user, error) {
		if id != "active" {
			return nil, nil
		}
		return &user{id}, nil
	})
	provider := &aitest.Scripted{Caps: ai.Capabilities{Text: true}, Steps: []aitest.Step{{Response: ai.Response{Parts: []ai.Part{{Text: "ok"}}, FinishReason: "stop"}}}}
	client, e := ai.New(ai.Config{}, ai.ProviderRegistration{Name: "stub", Provider: provider})
	check(t, e)
	loc := lang.Package{CatalogFS: fstest.MapFS{"en.json": {Data: []byte(`{"ready":"Ready"}`)}, "ar.json": {Data: []byte(`{"ready":"جاهز"}`)}}, Config: &i18n.Config{Default: "en", Supported: []string{"en", "ar"}}, AutoAPI: true, PublicHeaderOnly: true}
	type region struct {
		Country string `settings:"country"`
	}
	def := settings.Define("region", region{"AE"})
	manager := settings.New(memory.New())
	check(t, settings.Register(manager, def))
	pref, e := prefs.New(manager, prefs.Options{})
	check(t, e)
	machine, e := states.New(states.Options{})
	check(t, e)
	cfg := kit.DefaultServerConfig()
	cfg.TLS.Mode = kit.LoopbackDev
	ext, e := rpc.New(cfg)
	check(t, e)
	sql, e := sqlserver.NewManager(sqlserver.Config{Host: "localhost", Database: "demo", User: "test", Password: tc.Namespace()})
	check(t, e)
	t.Cleanup(func() { check(t, sql.Close()) })
	pool, e := ch.ParseURL("http://127.0.0.1:8123/default", "http")
	check(t, e)
	reports, e := ch.NewManager(ch.Config{"reports": pool})
	check(t, e)
	t.Cleanup(func() { check(t, reports.Close()) })
	packages := []framework.Package{loc, pref, machine, ext, sqlbridge.Package{Manager: sql}, analytics.Package{Manager: reports}, chat.Package{Client: client},
		mongo.New(func(c *mongo.Config) { c.URI = "mongodb://127.0.0.1:27017"; c.Database = tc.Namespace() }),
		mq.NewPackage(func(c *mq.Config) { *c = mq.Config{URI: "amqp://127.0.0.1:5672/", Prefix: tc.Namespace()} })}
	app := laraveltest.New(t, framework.Options{QueryListener: observe.Queries(tel), Drivers: []db.Driver{sqlite.Driver}, Packages: packages, Routes: framework.Routes{API: func(r *routing.Router, _ *config.Config) {
		r.Middleware(observe.Middleware(tel), auth.Via(guard.Guard(svc, resolver))).Get("/ready", func(req *web.Request) *web.Response {
			ctx := req.Context()
			if auth.User[user](ctx).id != "active" || states.From(ctx) != machine || sqlbridge.From(ctx) != sql || analytics.From(ctx) != reports || rpc.From(ctx) == nil || mongo.From(ctx) == nil {
				t.Error("application service mismatch")
				return web.Text("invalid").WithStatus(500)
			}
			s, e := settings.Load(ctx, prefs.From(ctx), def)
			check(t, e)
			invalid, e := validation.Validate(ctx, &s.Value, rule.Field(&s.Value.Country, rule.Required, rules.CountryCode().Allow("AE")))
			check(t, e)
			if len(invalid) != 0 {
				t.Error("invalid region")
			}
			conn := db.From(ctx)
			_, e = conn.Exec(ctx, "CREATE TABLE entries(id INTEGER PRIMARY KEY, tenant_id INTEGER, deleted_at TIMESTAMP NULL)")
			check(t, e)
			_, e = conn.Exec(ctx, "INSERT INTO entries VALUES (1,7,NULL),(2,8,NULL),(3,7,CURRENT_TIMESTAMP)")
			check(t, e)
			store, e := sd.NewRepository(sd.Config[int64]{DB: scoped.Backend{}, Table: "entries", Tenant: 7, Columns: []string{"id", "tenant_id", "deleted_at"}, Scan: func(s sd.Scanner) (int64, error) {
				var id, tenant int64
				var deleted any
				e := s.Scan(&id, &tenant, &deleted)
				return id, e
			}})
			check(t, e)
			ids, e := store.Query().FindMany(ctx, 1, 2, 3)
			check(t, e)
			if len(ids) != 1 || ids[0] != 1 {
				t.Error("tenant or deletion predicate missing")
			}
			msg, e := lang.T(req, "ready", nil)
			check(t, e)
			result, e := chat.From(ctx).Generate(ctx, ai.ModelRef{Provider: "stub", Model: "demo"}, ai.Prompt(msg))
			check(t, e)
			return web.Text(msg + " " + result.Text())
		})
	}}}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:", "DB_WRITE_URL": "", "DB_READ_HOSTS": "", "DB_CONNECTION": "", "QUEUE_CONNECTION": "sync"}))
	app.GetJSON("/api/ready").AssertStatus(401)
	app.WithToken(token).WithHeader("Accept-Language", "ar").GetJSON("/api/ready").AssertOK().AssertSee("جاهز ok")
	metrics, e := telemetrytest.Collect(t.Context(), reader)
	check(t, e)
	if _, ok := metrics["db.client.operation.duration"]; !ok {
		t.Error("query metric missing")
	}
	if _, ok := metrics["http.server.request.duration"]; !ok {
		t.Error("request metric missing")
	}
}
