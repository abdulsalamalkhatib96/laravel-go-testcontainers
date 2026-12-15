package testcontainers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
	redis "github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

func probe(ctx context.Context, f *Fixture) error {
	switch f.Service() {
	case Postgres, MySQL:
		db, err := sql.Open(string(f.Service()), f.DSN())
		if err != nil {
			return err
		}
		defer db.Close()
		query := "SELECT 1, current_database()"
		if f.Service() == MySQL {
			query = "SELECT 1, DATABASE()"
		}
		var n int
		var name string
		if err = db.QueryRowContext(ctx, query).Scan(&n, &name); err != nil {
			return err
		}
		if n != 1 || name != f.db {
			return errors.New("unexpected database")
		}
		return nil
	case Redis:
		opt, err := redis.ParseURL(f.URL())
		if err != nil {
			return err
		}
		opt.ContextTimeoutEnabled = true
		opt.MaxRetries = -1
		client := redis.NewClient(opt)
		defer client.Close()
		if err = client.Ping(ctx).Err(); err != nil {
			return err
		}
		key := Namespace()
		if err = client.Set(ctx, key, key, time.Minute).Err(); err != nil {
			return err
		}
		v, err := client.GetDel(ctx, key).Result()
		if err != nil {
			return err
		}
		if v != key {
			return errors.New("redis round trip mismatch")
		}
		return nil
	case MongoDB:
		client, err := mongo.Connect(options.Client().ApplyURI(f.URL()))
		if err != nil {
			return err
		}
		defer client.Disconnect(ctx)
		return client.Ping(ctx, readpref.Primary())
	case RabbitMQ:
		return broker(ctx, f.URL())
	case ClickHouse:
		req, err := http.NewRequestWithContext(ctx, "POST", f.URL(), strings.NewReader("SELECT 1, currentDatabase() FORMAT TabSeparated"))
		if err != nil {
			return err
		}
		tr := &http.Transport{DisableKeepAlives: true}
		client := http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode == 401 || res.StatusCode == 403 {
			return errors.New("authentication failed")
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, 256))
		if err != nil {
			return err
		}
		if res.StatusCode != 200 || string(body) != "1\t"+f.db+"\n" {
			return fmt.Errorf("unexpected ClickHouse response (%d)", res.StatusCode)
		}
		return nil
	}
	return errors.New("unknown service")
}
func broker(ctx context.Context, uri string) error {
	var stop func() bool
	conn, err := amqp.DialConfig(uri, amqp.Config{Dial: func(network, addr string) (net.Conn, error) {
		c, err := new(net.Dialer).DialContext(ctx, network, addr)
		if err == nil {
			stop = context.AfterFunc(ctx, func() { c.Close() })
		}
		return c, err
	}})
	if stop != nil {
		defer stop()
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	q, err := ch.QueueDeclare(Namespace(), false, true, true, false, nil)
	if err != nil {
		return err
	}
	if err = ch.Confirm(false); err != nil {
		return err
	}
	msgs, err := ch.ConsumeWithContext(ctx, q.Name, "", false, true, false, false, nil)
	if err != nil {
		return err
	}
	confirm, err := ch.PublishWithDeferredConfirmWithContext(ctx, "", q.Name, true, false, amqp.Publishing{Body: []byte(q.Name)})
	if err != nil {
		return err
	}
	ack, err := confirm.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ack {
		return errors.New("publish rejected")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case msg, ok := <-msgs:
		if !ok || string(msg.Body) != q.Name {
			return errors.New("delivery mismatch")
		}
		return msg.Ack(false)
	}
}
