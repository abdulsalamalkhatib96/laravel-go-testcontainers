package testcontainers

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/clickhouse"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
	"net"
	"net/url"
	"reflect"
	"strings"
	"time"
)

func imageOf(s Service) string {
	switch s {
	case Postgres:
		return "postgres:16.14"
	case MySQL:
		return "mysql:8.4.9"
	case Redis:
		return "redis:7.4.9"
	case MongoDB:
		return "mongo:7.0.32"
	case RabbitMQ:
		return "rabbitmq:4.4.1"
	case ClickHouse:
		return "clickhouse/clickhouse-server:25.8.18.1"
	}
	return ""
}

// Some Docker providers panic during discovery when there is no socket.
func available(ctx context.Context) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("provider discovery: %v", v)
		}
	}()
	c, err := tc.NewDockerClientWithOpts(ctx)
	if err != nil {
		return err
	}
	return c.Close()
}

func launch(ctx context.Context, f *Fixture, name string, nw *tc.DockerNetwork) error {
	s := f.Service()
	if err := available(ctx); err != nil {
		return &Error{s, Docker, err}
	}
	user, pass := "fixture", rand.Text()
	f.db = Namespace()
	img := imageOf(s)
	var c tc.Container
	var err error
	var port, scheme, query string
	var opts []tc.ContainerCustomizer
	if nw != nil {
		opts = append(opts, network.WithNetwork([]string{name}, nw))
	}
	only := func(p string) tc.CustomizeRequestOption {
		return func(r *tc.GenericContainerRequest) error { r.ExposedPorts = []string{p + "/tcp"}; return nil }
	}
	switch s {
	case Postgres:
		port, scheme, query = "5432", "postgres", "sslmode=disable"
		c, err = postgres.Run(ctx, img, append(opts, postgres.WithUsername(user), postgres.WithPassword(pass), postgres.WithDatabase(f.db), tc.WithWaitStrategy(wait.ForListeningPort("5432/tcp")))...)
	case MySQL:
		port, scheme, query = "3306", "mysql", "charset=utf8mb4&parseTime=true"
		c, err = mysql.Run(ctx, img, append(opts, mysql.WithUsername(user), mysql.WithPassword(pass), mysql.WithDatabase(f.db), only(port))...)
	case Redis:
		port, scheme, user, f.db = "6379", "redis", "default", "0"
		c, err = redis.Run(ctx, img, append(opts, tc.WithCmd("redis-server", "--requirepass", pass))...)
	case MongoDB:
		port, scheme, query = "27017", "mongodb", "authSource=admin&directConnection=true"
		if f.spec.ReplicaSet {
			opts = append(opts, mongodb.WithReplicaSet("rs0"))
			query += "&replicaSet=rs0"
		}
		c, err = mongodb.Run(ctx, img, append(opts, mongodb.WithUsername(user), mongodb.WithPassword(pass))...)
	case RabbitMQ:
		port, scheme, f.db = "5672", "amqp", ""
		c, err = rabbitmq.Run(ctx, img, append(opts, rabbitmq.WithAdminUsername(user), rabbitmq.WithAdminPassword(pass), only(port))...)
	case ClickHouse:
		port, scheme, query = "8123", "http", "database="+f.db
		c, err = clickhouse.Run(ctx, img, append(opts, clickhouse.WithUsername(user), clickhouse.WithPassword(pass), clickhouse.WithDatabase(f.db), only(port))...)
	}
	// Official modules can return a typed nil or a partial container on error.
	if c != nil && !reflect.ValueOf(c).IsNil() {
		f.owner.stop = func(cctx context.Context) error { return c.Terminate(cctx) }
	}
	if err != nil {
		stage := Startup
		if strings.Contains(strings.ToLower(err.Error()), "pull") {
			stage = Pull
		}
		return &Error{s, stage, err}
	}
	host, err := c.Host(ctx)
	if err != nil {
		return &Error{s, Startup, err}
	}
	mapped, err := c.MappedPort(ctx, port+"/tcp")
	if err != nil {
		return &Error{s, Startup, err}
	}
	if host == "" || mapped.Num() == 0 {
		return &Error{s, Startup, errors.New("missing mapped endpoint")}
	}
	f.configure(scheme, net.JoinHostPort(host, mapped.Port()), user, pass, query)
	return ready(ctx, f)
}
func (f *Fixture) configure(scheme, addr, user, password, query string) {
	path := "/" + f.db
	if f.Service() == ClickHouse {
		path = "/"
	}
	f.endpoint = url.URL{Scheme: scheme, Host: addr, User: url.UserPassword(user, password), Path: path, RawQuery: query}
	f.dsn = f.URL()
	if f.Service() == MySQL {
		f.dsn = fmt.Sprintf("%s:%s@tcp(%s)/%s?%s", user, password, addr, f.db, query)
	}
}
func ready(ctx context.Context, f *Fixture) error {
	delay := 50 * time.Millisecond
	for {
		c, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := probe(c, f)
		cancel()
		if err == nil {
			return nil
		}
		msg := strings.ToLower(err.Error())
		for _, m := range []string{"authentication failed", "access denied", "wrongpass", "authenticationfailed", "access refused", "authentication_failure"} {
			if strings.Contains(msg, m) {
				return &Error{f.Service(), Authentication, err}
			}
		}
		select {
		case <-ctx.Done():
			return &Error{f.Service(), Readiness, errors.Join(ctx.Err(), err)}
		case <-time.After(delay):
			delay = min(delay*2, time.Second)
		}
	}
}
