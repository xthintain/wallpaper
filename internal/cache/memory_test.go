package cache

import (
	"testing"
	"time"
)

func TestExpires(t *testing.T) {
	mem := New()
	now := time.Now()
	mem.now = func() time.Time { return now }
	mem.Set("k", "v", time.Second)
	if got, ok := mem.Get("k"); !ok || got != "v" {
		t.Fatalf("got %v ok %v", got, ok)
	}
	now = now.Add(2 * time.Second)
	if _, ok := mem.Get("k"); ok {
		t.Fatal("过期后仍命中")
	}
}
