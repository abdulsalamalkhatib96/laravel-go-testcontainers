//go:build integration

package ecosystem

import (
	"context"
	"testing"
	"time"

	ch "github.com/abdulsalamalkhatib96/laravel-go-clickhouse"
	mongo "github.com/abdulsalamalkhatib96/laravel-go-mongodb"
	mq "github.com/abdulsalamalkhatib96/laravel-go-queue-rabbitmq"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Connect directly with each fixture URL so fixture and driver version,
// authentication and DSN mismatches fail in the shared dependency graph.
func TestServiceContracts(t *testing.T) {
	t.Run("rabbitmq", func(t *testing.T) {
		f := tc.Require(t.Context(), t, tc.Spec{Service: tc.RabbitMQ, Timeout: 4 * time.Minute})
		d, e := mq.New(mq.Config{URI: f.URL(), Prefix: tc.Namespace()})
		check(t, e)
		defer d.Close()
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		check(t, d.Ping(ctx))
		check(t, d.Push(ctx, "default", []byte("fixture"), 0))
		for {
			job, e := d.Reserve(ctx, []string{"default"})
			check(t, e)
			if job == nil {
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(50 * time.Millisecond):
					continue
				}
			}
			if string(job.Payload()) != "fixture" {
				t.Fatal("message payload mismatch")
			}
			ok, e := job.Delete(ctx)
			check(t, e)
			if !ok {
				t.Fatal("delivery not acknowledged")
			}
			break
		}
		t.Run("postgres_outbox_replay", func(t *testing.T) { verifyOutboxReplay(t, d) })
	})
	t.Run("clickhouse", func(t *testing.T) {
		f := tc.Require(t.Context(), t, tc.Spec{Service: tc.ClickHouse, Timeout: 4 * time.Minute})
		p, e := ch.ParseHTTPFixture(f.URL())
		check(t, e)
		m, e := ch.NewManager(ch.Config{"reports": p})
		check(t, e)
		defer m.Close()
		c, e := m.Connection("reports")
		check(t, e)
		rows, e := c.Query(t.Context(), "SELECT currentDatabase() AS db")
		check(t, e)
		names, e := ch.Collect(rows, []string{"db"}, func(r ch.Rows) (string, error) { var name string; err := r.Scan(&name); return name, err })
		check(t, e)
		if len(names) != 1 || names[0] != f.Database() {
			t.Fatal("fixture database mismatch")
		}
	})
	t.Run("mongodb", func(t *testing.T) {
		f := tc.Require(t.Context(), t, tc.Spec{Service: tc.MongoDB, Timeout: 4 * time.Minute})
		m, e := mongo.NewService(mongo.Config{URI: f.URL(), Database: f.Database(), OperationTimeout: 15 * time.Second})
		check(t, e)
		defer m.Close(context.Background())
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		check(t, m.Ping(ctx))
		db, e := m.Database()
		check(t, e)
		c := db.Collection("events")
		_, e = c.InsertOne(ctx, bson.M{"_id": 1})
		check(t, e)
		n, e := c.CountDocuments(ctx, bson.M{})
		check(t, e)
		if n != 1 {
			t.Fatal("fixture count mismatch")
		}
		t.Run("tenant_visibility", func(t *testing.T) { verifyMongoVisibility(t, ctx, m) })
	})
}
