package testcontainers

import (
	"context"
	"errors"
	"fmt"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"regexp"
	"sync"
	"testing"
	"time"
)

type Node struct {
	Name      string
	Spec      Spec
	DependsOn []string
}
type SuiteSpec struct {
	Services    []Node
	Parallelism int
	Network     bool
}
type Suite struct {
	fixtures map[string]*Fixture
	order    []string
	network  resource
}

func (s *Suite) Get(name string) *Fixture { return s.fixtures[name] }
func (s *Suite) Close(ctx context.Context) error {
	var errs []error
	for i := len(s.order) - 1; i >= 0; i-- {
		errs = append(errs, s.Get(s.order[i]).Close(ctx))
	}
	return errors.Join(append(errs, s.network.close(ctx, "network"))...)
}
func plan(spec SuiteSpec) ([][]Node, error) {
	bad := func(reason string) ([][]Node, error) { return nil, &Error{"suite", Configuration, errors.New(reason)} }
	if len(spec.Services) == 0 || spec.Parallelism < 0 {
		return bad("empty suite or negative parallelism")
	}
	names := map[string]bool{}
	valid := regexp.MustCompile("^[a-z][a-z0-9-]{0,61}[a-z0-9]$|^[a-z]$")
	for _, n := range spec.Services {
		if names[n.Name] || !valid.MatchString(n.Name) || n.Spec.Timeout < 0 || n.Spec.ReplicaSet && n.Spec.Service != MongoDB || imageOf(n.Spec.Service) == "" {
			return bad("invalid name, duplicate or invalid service options")
		}
		names[n.Name] = true
	}
	var levels [][]Node
	done := map[string]bool{}
	for len(done) < len(names) {
		var level []Node
	next:
		for _, n := range spec.Services {
			if done[n.Name] {
				continue
			}
			for _, dep := range n.DependsOn {
				if !done[dep] {
					continue next
				}
			}
			level = append(level, n)
		}
		if len(level) == 0 {
			return bad("unknown dependency or cycle")
		}
		levels = append(levels, level)
		for _, n := range level {
			done[n.Name] = true
		}
	}
	return levels, nil
}

type launchFunc func(context.Context, *Fixture, string, *tc.DockerNetwork) error

func StartSuite(ctx context.Context, t testing.TB, spec SuiteSpec) (*Suite, error) {
	t.Helper()
	return run(ctx, t, spec, launch)
}
func run(ctx context.Context, t testing.TB, spec SuiteSpec, start launchFunc) (*Suite, error) {
	levels, err := plan(spec)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, &Error{"suite", Startup, err}
	}
	s := &Suite{fixtures: make(map[string]*Fixture)}
	// Register before any acquisition. Workers only populate preallocated slots.
	rolledBack := false
	rollback := func() error { rolledBack = true; return s.Close(ctx) }
	t.Cleanup(func() {
		if rolledBack {
			return
		}
		if err := s.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	var nw *tc.DockerNetwork
	if spec.Network {
		c, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if err := available(c); err != nil {
			return nil, &Error{"network", Docker, err}
		}
		nw, err = network.New(c)
		if nw != nil {
			s.network.stop = nw.Remove
		}
		if err != nil {
			return nil, errors.Join(&Error{"network", Startup, err}, rollback())
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	limit := spec.Parallelism
	if limit == 0 {
		limit = 2
	}
	sem := make(chan struct{}, min(limit, len(spec.Services)))
	for _, level := range levels {
		var wg sync.WaitGroup
		errs := make([]error, len(level))
		for i, n := range level {
			f := &Fixture{spec: n.Spec, owner: &resource{}}
			s.fixtures[n.Name] = f
			s.order = append(s.order, n.Name)
			wg.Go(func() {
				// Convert provider panics inside the worker so acquired resources still roll back.
				defer func() {
					if recover() != nil {
						errs[i] = &Error{n.Spec.Service, Startup, errors.New("container provider panicked")}
						cancel()
					}
				}()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}
				if ctx.Err() != nil {
					return
				}
				timeout := n.Spec.Timeout
				if timeout == 0 {
					timeout = 2 * time.Minute
				}
				c, stop := context.WithTimeout(ctx, timeout)
				defer stop()
				err := start(c, f, n.Name, nw)
				if err == nil && c.Err() != nil {
					err = &Error{n.Spec.Service, Startup, c.Err()}
				}
				if err != nil {
					errs[i] = fmt.Errorf("%s: %w", n.Name, err)
					cancel()
				}
			})
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			return nil, errors.Join(err, rollback())
		}
		if ctx.Err() != nil {
			return nil, errors.Join(&Error{"suite", Startup, ctx.Err()}, rollback())
		}
	}
	return s, nil
}
