// Package testcontainers owns short-lived, authenticated services for Go tests.
package testcontainers

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"
)

type Service string

const (
	Postgres   Service = "postgres"
	MySQL      Service = "mysql"
	Redis      Service = "redis"
	MongoDB    Service = "mongodb"
	RabbitMQ   Service = "rabbitmq"
	ClickHouse Service = "clickhouse"
)

type Spec struct {
	Service    Service
	Timeout    time.Duration
	ReplicaSet bool // MongoDB single node only
}
type Stage string

const (
	Configuration  Stage = "configuration"
	Docker         Stage = "docker unavailable"
	Pull           Stage = "pull"
	Startup        Stage = "startup"
	Readiness      Stage = "readiness"
	Authentication Stage = "authentication"
	Cleanup        Stage = "cleanup"
)

// Error suppresses potentially sensitive driver diagnostics. Unwrap only in trusted code.
type Error struct {
	Service Service
	Stage   Stage
	Err     error
}

func (e *Error) Error() string {
	s := fmt.Sprintf("testcontainers %s: %s", e.Service, e.Stage)
	if errors.Is(e.Err, context.DeadlineExceeded) {
		return s + ": deadline exceeded"
	}
	if errors.Is(e.Err, context.Canceled) {
		return s + ": canceled"
	}
	return s
}
func (e *Error) Unwrap() error { return e.Err }

type resource struct {
	once sync.Once
	stop func(context.Context) error
	err  error
}

func (r *resource) close(ctx context.Context, s Service) error {
	r.once.Do(func() {
		if r.stop == nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := r.stop(ctx); err != nil {
			r.err = &Error{s, Cleanup, err}
		}
	})
	return r.err
}

// Fixture owns one container. URL and DSN contain credentials.
type Fixture struct {
	spec     Spec
	endpoint url.URL
	dsn      string
	db       string
	owner    *resource
}

func (f *Fixture) Service() Service    { return f.spec.Service }
func (f *Fixture) Database() string    { return f.db }
func (f *Fixture) URL() string         { return f.endpoint.String() }
func (f *Fixture) DSN() string         { return f.dsn }
func (f *Fixture) RedactedURL() string { return f.endpoint.Redacted() }
func (f *Fixture) String() string      { return f.RedactedURL() }
func (f *Fixture) GoString() string    { return f.String() }
func (f *Fixture) Close(ctx context.Context) error {
	if f.owner == nil {
		return nil
	}
	return f.owner.close(ctx, f.Service())
}

// Namespace returns a fresh identifier suitable for a key prefix, table or queue.
func Namespace() string { var b [12]byte; rand.Read(b[:]); return fmt.Sprintf("tc_%x", b) }

func Start(ctx context.Context, t testing.TB, s Spec) (*Fixture, error) {
	t.Helper()
	suite, err := StartSuite(ctx, t, SuiteSpec{Services: []Node{{Name: "service", Spec: s}}})
	if err != nil {
		return nil, err
	}
	return suite.Get("service"), nil
}
func Require(ctx context.Context, t testing.TB, s Spec) *Fixture {
	t.Helper()
	f, err := Start(ctx, t, s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
