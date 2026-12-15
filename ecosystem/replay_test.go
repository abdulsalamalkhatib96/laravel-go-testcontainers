//go:build integration

package ecosystem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	mongo "github.com/abdulsalamalkhatib96/laravel-go-mongodb"
	mq "github.com/abdulsalamalkhatib96/laravel-go-queue-rabbitmq"
	"github.com/abdulsalamalkhatib96/laravel-go-settings/audit"
	"github.com/abdulsalamalkhatib96/laravel-go-settings/repository"
	"github.com/abdulsalamalkhatib96/laravel-go-settings/repository/sqlstore"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	adapter "github.com/abdulsalamalkhatib96/laravel-go-validation-rules/adapters/mongodb"
	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
	_ "github.com/lib/pq"
	"go.laravel.com/validation"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Recreate the delivery gap after broker confirmation but before marking
// the outbox delivered. Replay is deliberate; consumer deduplication is mandatory.
func verifyOutboxReplay(t *testing.T, broker *mq.Driver) {
	t.Helper()
	f := tc.Require(t.Context(), t, tc.Spec{Service: tc.Postgres, Timeout: 4 * time.Minute})
	db, err := sql.Open("postgres", f.DSN())
	check(t, err)
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	ctx = audit.WithActor(ctx, "fixture-worker")
	source, err := sqlstore.New(db, sqlstore.PostgreSQL)
	check(t, err)
	check(t, source.Migrate(ctx))
	_, err = db.ExecContext(ctx, "CREATE TABLE applied_events (id text PRIMARY KEY)")
	check(t, err)
	config := audit.Config{OutboxCapacity: 2}
	repo, err := audit.New(source, config)
	check(t, err)
	key := repository.GroupKey{Scope: "tenant-7", Group: "region"}
	_, err = repo.Create(ctx, key, repository.Record{Values: map[string]json.RawMessage{"country": json.RawMessage(`"AE"`)}})
	check(t, err)
	publish := func(ctx context.Context, event audit.Event) error {
		return broker.Push(ctx, "default", []byte(event.ID), 0)
	}
	gap := errors.New("interrupted before outbox acknowledgement")
	n, err := repo.PublishPending(ctx, key, 1, func(ctx context.Context, event audit.Event) error {
		if err := publish(ctx, event); err != nil {
			return err
		}
		return gap
	})
	if n != 0 || !errors.Is(err, gap) {
		t.Fatalf("expected pending delivery after simulated interruption, count=%d err=%v", n, err)
	}
	restarted, err := audit.New(source, config)
	check(t, err)
	targets, _, err := restarted.PendingTargets(ctx, "", 10)
	check(t, err)
	if len(targets) != 1 || targets[0] != key {
		t.Fatal("durable pending target missing")
	}
	pending, err := restarted.PendingEvents(ctx, key, 1)
	check(t, err)
	if len(pending) != 1 || pending[0].ID == "" {
		t.Fatal("missing durable event ID")
	}
	n, err = restarted.PublishPending(ctx, key, 1, publish)
	check(t, err)
	if n != 1 {
		t.Fatal("replay did not complete")
	}
	targets, _, err = restarted.PendingTargets(ctx, "", 10)
	check(t, err)
	if len(targets) != 0 {
		t.Fatal("confirmed event still pending")
	}
	var applied int64
	for delivered := 0; delivered < 2; {
		check(t, ctx.Err())
		job, err := broker.Reserve(ctx, []string{"default"})
		check(t, err)
		if job == nil {
			time.Sleep(30 * time.Millisecond)
			continue
		}
		if string(job.Payload()) != pending[0].ID {
			t.Fatal("event ID changed after replay")
		}
		result, err := db.ExecContext(ctx, "INSERT INTO applied_events(id) VALUES ($1) ON CONFLICT (id) DO NOTHING", string(job.Payload()))
		check(t, err)
		count, err := result.RowsAffected()
		check(t, err)
		applied += count
		held, err := job.Delete(ctx)
		check(t, err)
		if !held {
			t.Fatal("consumer acknowledgement lost")
		}
		delivered++
	}
	if applied != 1 {
		t.Fatalf("expected one persisted effect after duplicate delivery, got %d", applied)
	}
}

// A scoped reader and a batch validator should agree on tenant visibility
// and soft deletion in the same real collection.
func verifyMongoVisibility(t *testing.T, ctx context.Context, svc *mongo.Service) {
	t.Helper()
	type item struct {
		ID     string `bson:"_id"`
		Tenant int    `bson:"tenant"`
	}
	tenant := bson.D{{Key: "tenant", Value: 7}}
	items, err := mongo.Collection[item](svc, "items", mongo.WithSoftDeletes(), mongo.WithGlobalScope("tenant", tenant))
	check(t, err)
	for _, row := range []item{{"visible", 7}, {"other", 8}, {"removed", 7}} {
		_, err = items.Create(ctx, row)
		check(t, err)
	}
	_, err = items.DeleteByID(ctx, "removed")
	check(t, err)
	lookup, err := adapter.Lookup[string](items.Raw(), "_id", bson.D{{Key: "tenant", Value: 7}, {Key: "deleted_at", Value: nil}})
	check(t, err)
	r := rules.ModelsExist(lookup)
	for _, id := range []string{"visible", "other", "removed", "absent"} {
		_, readErr := items.Find(ctx, id)
		validationErr := r.Validate(ctx, validation.Field{Present: true, Value: []string{"visible", id}})
		if id == "visible" {
			check(t, readErr)
			check(t, validationErr)
			continue
		}
		var failure *validation.Failure
		if !errors.Is(readErr, mongo.ErrNotFound) || !errors.As(validationErr, &failure) {
			t.Fatalf("expected hidden item, got %v / %v", readErr, validationErr)
		}
	}
}
