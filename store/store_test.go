package store

import (
	"testing"
	"time"
)

func TestSetAndGet(t *testing.T) {
	s := New()
	s.Set("name", "alice")

	val, ok := s.Get("name")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if val != "alice" {
		t.Fatalf("expected 'alice', got '%s'", val)
	}
}

func TestGetMissingKey(t *testing.T) {
	s := New()
	_, ok := s.Get("ghost")
	if ok {
		t.Fatal("expected missing key to return false")
	}
}

func TestDel(t *testing.T) {
	s := New()
	s.Set("a", "1")
	s.Set("b", "2")

	count := s.Del("a", "b", "c") // "c" doesn't exist
	if count != 2 {
		t.Fatalf("expected 2 deletions, got %d", count)
	}

	_, ok := s.Get("a")
	if ok {
		t.Fatal("expected 'a' to be deleted")
	}
}

func TestExpire(t *testing.T) {
	s := New()
	s.Set("temp", "value")

	// Set a 50ms TTL
	ok := s.Expire("temp", 50*time.Millisecond)
	if !ok {
		t.Fatal("expected Expire to return true for existing key")
	}

	// Should still exist immediately
	_, ok = s.Get("temp")
	if !ok {
		t.Fatal("expected key to exist before TTL")
	}

	// Wait for it to expire
	time.Sleep(60 * time.Millisecond)

	_, ok = s.Get("temp")
	if ok {
		t.Fatal("expected key to be expired")
	}
}

func TestExpireNonExistentKey(t *testing.T) {
	s := New()
	ok := s.Expire("ghost", time.Second)
	if ok {
		t.Fatal("expected Expire to return false for missing key")
	}
}

func TestSetEx(t *testing.T) {
	s := New()
	s.SetEx("session", "abc123", 50*time.Millisecond)

	val, ok := s.Get("session")
	if !ok || val != "abc123" {
		t.Fatal("expected key to exist with value 'abc123'")
	}

	time.Sleep(60 * time.Millisecond)

	_, ok = s.Get("session")
	if ok {
		t.Fatal("expected key to be expired after TTL")
	}
}

func TestOverwrite(t *testing.T) {
	s := New()
	s.Set("key", "first")
	s.Set("key", "second")

	val, _ := s.Get("key")
	if val != "second" {
		t.Fatalf("expected 'second', got '%s'", val)
	}
}