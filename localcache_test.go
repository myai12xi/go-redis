package redis

import (
	"testing"
	"time"
)

func TestLocalCacheSetGet(t *testing.T) {
	c := NewLocalCache(nil, time.Minute, 100)

	c.Set("foo", "bar")
	v, ok := c.Get("foo")
	if !ok || v != "bar" {
		t.Fatalf("expected bar, got %q (ok=%v)", v, ok)
	}
}

func TestLocalCacheMiss(t *testing.T) {
	c := NewLocalCache(nil, time.Minute, 100)

	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected miss for unknown key")
	}
}

func TestLocalCacheInvalidate(t *testing.T) {
	c := NewLocalCache(nil, time.Minute, 100)

	c.Set("foo", "bar")
	c.Invalidate("foo")
	if _, ok := c.Get("foo"); ok {
		t.Fatal("expected miss after invalidate")
	}
}
