package mlb

import (
	"sync"
	"testing"
	"time"
)

func TestInMemoryCache_GetSet(t *testing.T) {
	c := NewInMemoryCache(10)
	if _, ok := c.Get("missing"); ok {
		t.Error("expected miss on empty cache")
	}
	c.Set("key1", []byte("value1"), time.Minute)
	got, ok := c.Get("key1")
	if !ok {
		t.Fatal("expected hit")
	}
	if string(got) != "value1" {
		t.Errorf("got %q, want %q", string(got), "value1")
	}
}

func TestInMemoryCache_TTLExpiry(t *testing.T) {
	c := NewInMemoryCache(10)
	c.Set("expires", []byte("data"), 50*time.Millisecond)
	if _, ok := c.Get("expires"); !ok {
		t.Fatal("expected hit before expiry")
	}
	time.Sleep(60 * time.Millisecond)
	if _, ok := c.Get("expires"); ok {
		t.Error("expected miss after expiry")
	}
}

func TestInMemoryCache_ZeroTTL_NoExpiration(t *testing.T) {
	c := NewInMemoryCache(10)
	c.Set("forever", []byte("data"), 0)
	time.Sleep(10 * time.Millisecond)
	if _, ok := c.Get("forever"); !ok {
		t.Error("expected hit with zero TTL (no expiration)")
	}
}

func TestInMemoryCache_LRUEviction(t *testing.T) {
	c := NewInMemoryCache(3)
	c.Set("a", []byte("1"), time.Minute)
	c.Set("b", []byte("2"), time.Minute)
	c.Set("c", []byte("3"), time.Minute)
	c.Set("d", []byte("4"), time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Error("expected 'a' to be evicted")
	}
	if _, ok := c.Get("b"); !ok {
		t.Error("expected 'b' to still be present")
	}
	if _, ok := c.Get("d"); !ok {
		t.Error("expected 'd' to be present")
	}
}

func TestInMemoryCache_AccessUpdatesLRU(t *testing.T) {
	c := NewInMemoryCache(3)
	c.Set("a", []byte("1"), time.Minute)
	c.Set("b", []byte("2"), time.Minute)
	c.Set("c", []byte("3"), time.Minute)
	c.Get("a") // moves "a" to front
	c.Set("d", []byte("4"), time.Minute) // should evict "b" not "a"
	if _, ok := c.Get("a"); !ok {
		t.Error("expected 'a' to survive (was accessed recently)")
	}
	if _, ok := c.Get("b"); ok {
		t.Error("expected 'b' to be evicted")
	}
}

func TestInMemoryCache_UpdateExistingKey(t *testing.T) {
	c := NewInMemoryCache(3)
	c.Set("a", []byte("old"), time.Minute)
	c.Set("a", []byte("new"), time.Minute)
	got, ok := c.Get("a")
	if !ok {
		t.Fatal("expected hit")
	}
	if string(got) != "new" {
		t.Errorf("got %q, want %q", string(got), "new")
	}
}

func TestInMemoryCache_Concurrent(t *testing.T) {
	c := NewInMemoryCache(100)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		key := string(rune('a' + i%26))
		go func() {
			defer wg.Done()
			c.Set(key, []byte("val"), time.Minute)
		}()
		go func() {
			defer wg.Done()
			c.Get(key)
		}()
	}
	wg.Wait()
}
