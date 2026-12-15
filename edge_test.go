package testcontainers

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
)

func TestDeadlineRollsBackPartialStart(t *testing.T) {
	var freed atomic.Bool
	_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{Name: "db", Spec: Spec{Service: Postgres, Timeout: time.Millisecond}}}}, func(ctx context.Context, f *Fixture, _ string, _ *tc.DockerNetwork) error {
		f.owner.stop = func(clean context.Context) error { freed.Store(true); return clean.Err() }
		<-ctx.Done()
		return &Error{Postgres, Readiness, ctx.Err()}
	})
	var typed *Error
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &typed) || typed.Stage != Readiness || !freed.Load() {
		t.Fatal("lost timeout or partial resource", err)
	}
}

func TestDockerUnavailable(t *testing.T) {
	unavailable := errors.New("no provider")
	_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{Name: "db", Spec: Spec{Service: MySQL}}}}, func(context.Context, *Fixture, string, *tc.DockerNetwork) error {
		return &Error{MySQL, Docker, unavailable}
	})
	if !errors.Is(err, unavailable) {
		t.Fatal(err)
	}
}

func TestPanicUnwindsOwnedResources(t *testing.T) {
	var freed bool
	t.Run("application", func(t *testing.T) {
		defer func() {
			if recover() != "migration failed" {
				t.Error("lost application panic")
			}
		}()
		_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{Name: "db", Spec: Spec{Service: MySQL}}}}, func(_ context.Context, f *Fixture, _ string, _ *tc.DockerNetwork) error {
			f.owner.stop = func(context.Context) error { freed = true; return nil }
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		panic("migration failed")
	})
	if !freed {
		t.Fatal("container leaked")
	}
}

func FuzzNetworkAlias(f *testing.F) {
	for _, name := range []string{"db", "a-b", "-bad", "a\x00b", "db/host", "db:123", "*", ""} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) {
		levels, err := plan(SuiteSpec{Services: []Node{{Name: name, Spec: Spec{Service: Redis}}}})
		if err != nil {
			return
		}
		if len(levels) != 1 || len(name) == 0 || len(name) > 63 || name[0] < 'a' || name[0] > 'z' || name[len(name)-1] == '-' {
			t.Fatal("invalid alias accepted")
		}
		for _, r := range name {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				t.Fatal("non-DNS character")
			}
		}
	})
}

func TestProviderPanicRollsBack(t *testing.T) {
	var freed atomic.Int32
	_, err := run(t.Context(), t, SuiteSpec{Services: []Node{{Name: "db", Spec: Spec{Service: Postgres}}, {Name: "cache", Spec: Spec{Service: Redis}, DependsOn: []string{"db"}}}}, func(_ context.Context, f *Fixture, name string, _ *tc.DockerNetwork) error {
		f.owner.stop = func(context.Context) error { freed.Add(1); return nil }
		if name == "cache" {
			panic("private provider diagnostic")
		}
		return nil
	})
	var typed *Error
	if !errors.As(err, &typed) || typed.Stage != Startup || typed.Service != Redis || freed.Load() != 2 {
		t.Fatalf("startup error %v, released %d", err, freed.Load())
	}
}
