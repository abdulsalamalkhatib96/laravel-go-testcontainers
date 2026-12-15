package testcontainers

import (
	"context"
	"errors"
	"fmt"
	tc "github.com/testcontainers/testcontainers-go"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlanRejectsBeforeDocker(t *testing.T) {
	a := Node{Name: "a", Spec: Spec{Service: Redis}}
	for _, nodes := range [][]Node{nil, {a, a}, {{Name: "a", Spec: a.Spec, DependsOn: []string{"a"}}}, {{Name: "a", Spec: a.Spec, DependsOn: []string{"b"}}}, {{Name: "bad/alias", Spec: a.Spec}}, {{Name: "a", Spec: Spec{Service: Redis, ReplicaSet: true}}}, {{Name: "x", Spec: Spec{Service: "redis:latest"}}}} {
		_, err := StartSuite(t.Context(), t, SuiteSpec{Services: nodes})
		var e *Error
		if !errors.As(err, &e) || e.Stage != Configuration {
			t.Fatal(err)
		}
	}
}
func TestRollback(t *testing.T) {
	var order []string
	failure := errors.New("probe")
	cleanup := errors.New("terminate")
	s := Spec{Service: Postgres}
	_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{"api", s, []string{"db"}}, {"db", s, nil}}}, func(_ context.Context, f *Fixture, name string, _ *tc.DockerNetwork) error {
		f.owner.stop = func(ctx context.Context) error {
			if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil {
				t.Error("cleanup context")
			}
			order = append(order, name)
			if name == "db" {
				return cleanup
			}
			return nil
		}
		if name == "api" {
			return failure
		}
		return nil
	})
	if !errors.Is(err, failure) || !errors.Is(err, cleanup) || strings.Join(order, ",") != "api,db" {
		t.Fatal(order, err)
	}
}
func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Start(ctx, t, Spec{Service: Redis}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var calls atomic.Int32
	r := &resource{stop: func(ctx context.Context) error { calls.Add(1); return ctx.Err() }}
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if err := r.close(ctx, Redis); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}
func TestParallelBound(t *testing.T) {
	spec := SuiteSpec{Parallelism: 2}
	for i := range 8 {
		spec.Services = append(spec.Services, Node{Name: fmt.Sprintf("db%d", i), Spec: Spec{Service: MySQL}})
	}
	var active atomic.Int32
	s, err := run(t.Context(), t, spec, func(_ context.Context, f *Fixture, _ string, _ *tc.DockerNetwork) error {
		if active.Add(1) > 2 {
			t.Error("limit exceeded")
		}
		defer active.Add(-1)
		f.db = Namespace()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, n := range spec.Services {
		db := s.Get(n.Name).Database()
		if seen[db] {
			t.Fatal("collision")
		}
		seen[db] = true
	}
}
func TestFailureCancelsSibling(t *testing.T) {
	started := make(chan struct{})
	s := Spec{Service: Redis, Timeout: time.Second}
	_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{"a", s, nil}, {"b", s, nil}}}, func(ctx context.Context, _ *Fixture, name string, _ *tc.DockerNetwork) error {
		if name == "a" {
			<-started
			return errors.New("startup")
		}
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestMappedIPv6AndRedaction(t *testing.T) {
	f := &Fixture{spec: Spec{Service: MySQL}, db: "test"}
	f.configure("mysql", "[::1]:31234", "user", "hidden", "charset=utf8mb4")
	if !strings.Contains(f.DSN(), "tcp([::1]:31234)") || strings.Contains(fmt.Sprintf("%s %v %#v %v", f, f, f, &Error{MySQL, Startup, errors.New(f.URL())}), "hidden") {
		t.Fatal("unsafe endpoint")
	}
}
func TestPoolOrder(t *testing.T) {
	var order []string
	t.Run("owner", func(t *testing.T) {
		_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{Name: "db", Spec: Spec{Service: Postgres}}}}, func(_ context.Context, f *Fixture, _ string, _ *tc.DockerNetwork) error {
			f.owner.stop = func(context.Context) error { order = append(order, "db"); return nil }
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { order = append(order, "pool") })
	})
	if strings.Join(order, ",") != "pool,db" {
		t.Fatal(order)
	}
}
