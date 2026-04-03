package store

import (
	"testing"
	"time"
)

func TestKVStoreSetGet(t *testing.T) {
	var kv KVStore

	kv.Set("name", "bob")
	val, err := kv.Get("name")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "bob" {
		t.Fatalf("expected 'bob', got '%s'", val)
	}
}

func TestKVStoreGetNotFound(t *testing.T) {
	var kv KVStore

	_, err := kv.Get("missing")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestKVStoreDelete(t *testing.T) {
	var kv KVStore

	kv.Set("key", "val")
	err := kv.Delete("key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = kv.Get("key")
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestKVStoreDeleteNotFound(t *testing.T) {
	var kv KVStore

	err := kv.Delete("nope")
	if err == nil {
		t.Fatal("expected error when deleting missing key")
	}
}

func TestKVStoreSetEx(t *testing.T) {
	var kv KVStore

	kv.SetEx("temp", "data", 1)

	val, err := kv.Get("temp")
	if err != nil {
		t.Fatalf("expected key to be alive, got error: %v", err)
	}
	if val != "data" {
		t.Fatalf("expected 'data', got '%s'", val)
	}
}

func TestKVStoreSetExExpiry(t *testing.T) {
	var kv KVStore

	kv.SetEx("temp", "data", 1)

	time.Sleep(1100 * time.Millisecond)

	_, err := kv.Get("temp")
	if err == nil {
		t.Fatal("expected key to be expired")
	}
}

func TestKVStoreTTL(t *testing.T) {
	var kv KVStore

	kv.Set("permanent", "val")
	result := kv.TTL("permanent")
	if result != "-1 (not found TTL)" {
		t.Fatalf("expected no TTL for permanent key, got '%s'", result)
	}

	result = kv.TTL("missing")
	if result != "(nil) key not found" {
		t.Fatalf("expected not found for missing key, got '%s'", result)
	}

	kv.SetEx("expiring", "val", 10)
	result = kv.TTL("expiring")
	if result == "(nil) key not found" || result == "0 (is expired)" {
		t.Fatalf("expected remaining time, got '%s'", result)
	}
}

func TestKVStoreTTLExpired(t *testing.T) {
	var kv KVStore

	kv.SetEx("temp", "val", 1)
	time.Sleep(1100 * time.Millisecond)

	result := kv.TTL("temp")
	if result != "0 (is expired)" {
		t.Fatalf("expected expired, got '%s'", result)
	}
}

func TestKVStoreKeys(t *testing.T) {
	var kv KVStore

	kv.Set("a", "1")
	kv.Set("b", "2")

	keys := kv.Keys()
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
}

func TestKVStoreKeysFiltersExpired(t *testing.T) {
	var kv KVStore

	kv.Set("alive", "yes")
	kv.SetEx("dead", "soon", 1)

	time.Sleep(1100 * time.Millisecond)

	keys := kv.Keys()
	if len(keys) != 1 {
		t.Fatalf("expected 1 active key, got %d", len(keys))
	}
	if keys[0] != "alive" {
		t.Fatalf("expected 'alive', got '%s'", keys[0])
	}
}

func TestKVStoreSize(t *testing.T) {
	var kv KVStore

	kv.Set("x", "1")
	kv.Set("y", "2")
	kv.Set("z", "3")

	if kv.Size() != 3 {
		t.Fatalf("expected size 3, got %d", kv.Size())
	}

	kv.Delete("y")
	if kv.Size() != 2 {
		t.Fatalf("expected size 2 after delete, got %d", kv.Size())
	}
}
