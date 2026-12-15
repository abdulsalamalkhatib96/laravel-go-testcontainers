package laravel

import (
	tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
	"testing"
)

func TestRejectMissing(t *testing.T) {
	for _, fs := range [][]*tc.Fixture{nil, {nil}, {new(tc.Fixture)}} {
		if _, err := NewTestOptions(fs...); err == nil {
			t.Fatal("accepted invalid fixture")
		}
	}
}
