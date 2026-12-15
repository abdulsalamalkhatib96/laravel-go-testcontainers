//go:build integration

package multi

import (
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"github.com/redis/go-redis/v9"
	"testing"
)

func TestSharedCache(t *testing.T) {
	s, err := tc.StartSuite(t.Context(), t, tc.SuiteSpec{Network: true, Services: []tc.Node{
		{Name: "db", Spec: tc.Spec{Service: tc.MySQL}},
		{Name: "cache", Spec: tc.Spec{Service: tc.Redis}, DependsOn: []string{"db"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	opt, err := redis.ParseURL(s.Get("cache").URL())
	if err != nil {
		t.Fatal("invalid cache endpoint")
	}
	cache := redis.NewClient(opt)
	t.Cleanup(func() { cache.Close() })
	for _, value := range []string{"one", "two"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			key := tc.Namespace() + ":user"
			if err := cache.Set(t.Context(), key, value, 0).Err(); err != nil {
				t.Fatal(err)
			}
			if actual, err := cache.Get(t.Context(), key).Result(); err != nil || actual != value {
				t.Fatal("cross-test contamination", err)
			}
		})
	}
}
