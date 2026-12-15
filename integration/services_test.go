//go:build integration

package integration

import (
	"context"
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"testing"
	"time"
)

func TestServices(t *testing.T) {
	for _, s := range []tc.Service{tc.Postgres, tc.MySQL, tc.Redis, tc.MongoDB, tc.RabbitMQ, tc.ClickHouse} {
		t.Run(string(s), func(t *testing.T) {
			f := tc.Require(t.Context(), t, tc.Spec{Service: s, Timeout: 4 * time.Minute})
			if f.RedactedURL() == f.URL() {
				t.Fatal("missing credentials")
			}
			if s == tc.Redis {
				opts, err := redis.ParseURL(f.URL())
				if err != nil {
					t.Fatal("invalid redis URL")
				}
				opts.MaxRetries = -1
				bad := *opts
				bad.Password = "incorrect"
				denied := redis.NewClient(&bad)
				defer denied.Close()
				if denied.Ping(t.Context()).Err() == nil {
					t.Fatal("accepted invalid password")
				}
				client := redis.NewClient(opts)
				defer client.Close()
				if err := client.Ping(t.Context()).Err(); err != nil {
					t.Fatal(err)
				}
				if err := f.Close(t.Context()); err != nil {
					t.Fatal(err)
				}
				if client.Ping(t.Context()).Err() == nil {
					t.Fatal("stale endpoint still serving")
				}
			}
			if err := f.Close(t.Context()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestReplicaTransaction(t *testing.T) {
	f := tc.Require(t.Context(), t, tc.Spec{Service: tc.MongoDB, ReplicaSet: true, Timeout: 4 * time.Minute})
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(f.URL()))
	if err != nil {
		t.Fatal("Mongo connection configuration")
	}
	defer client.Disconnect(ctx)
	coll := client.Database(f.Database()).Collection("orders")
	_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "number", Value: 1}}, Options: options.Index().SetUnique(true)})
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.StartSession()
	if err != nil {
		t.Fatal(err)
	}
	defer session.EndSession(ctx)
	row := bson.M{"number": 1}
	_, err = session.WithTransaction(ctx, func(c context.Context) (any, error) { return coll.InsertOne(c, row) })
	if err != nil {
		t.Fatal(err)
	}
	if n, err := coll.CountDocuments(ctx, row); err != nil || n != 1 {
		t.Fatal("transaction not committed", err)
	}
	if _, err := coll.InsertOne(ctx, row); !mongo.IsDuplicateKeyError(err) {
		t.Fatal("unique index not enforced", err)
	}
}
