package store

import "testing"

func TestSetAndGet(t *testing.T) {
	var hm HashMap

	hm.Set("name", "alice")
	val, found := hm.Get("name")

	if !found {
		t.Fatal("expected key 'name' to be found")
	}
	if val != "alice" {
		t.Fatalf("expected 'alice', got '%v'", val)
	}
}

func TestGetNotFound(t *testing.T) {
	var hm HashMap

	_, found := hm.Get("missing")
	if found {
		t.Fatal("expected key 'missing' to not be found")
	}
}

func TestSetOverwrite(t *testing.T) {
	var hm HashMap

	hm.Set("key", "v1")
	hm.Set("key", "v2")

	val, _ := hm.Get("key")
	if val != "v2" {
		t.Fatalf("expected 'v2', got '%v'", val)
	}

	if hm.Size() != 1 {
		t.Fatalf("expected size 1 after overwrite, got %d", hm.Size())
	}
}

func TestDelete(t *testing.T) {
	var hm HashMap

	hm.Set("key", "val")
	deleted := hm.Delete("key")

	if !deleted {
		t.Fatal("expected Delete to return true")
	}

	_, found := hm.Get("key")
	if found {
		t.Fatal("expected key to be gone after delete")
	}

	if hm.Size() != 0 {
		t.Fatalf("expected size 0 after delete, got %d", hm.Size())
	}
}

func TestDeleteNotFound(t *testing.T) {
	var hm HashMap

	deleted := hm.Delete("nope")
	if deleted {
		t.Fatal("expected Delete to return false for missing key")
	}
}

func TestKeys(t *testing.T) {
	var hm HashMap

	hm.Set("a", 1)
	hm.Set("b", 2)
	hm.Set("c", 3)

	keys := hm.Keys()
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}

	keySet := map[string]bool{}
	for _, k := range keys {
		keySet[k] = true
	}
	for _, expected := range []string{"a", "b", "c"} {
		if !keySet[expected] {
			t.Fatalf("expected key '%s' in Keys()", expected)
		}
	}
}

func TestCollisionChaining(t *testing.T) {
	var hm HashMap

	// Insert enough keys to guarantee collisions with 16 buckets
	for i := 0; i < 32; i++ {
		key := string(rune('A' + i))
		hm.Set(key, i)
	}

	for i := 0; i < 32; i++ {
		key := string(rune('A' + i))
		val, found := hm.Get(key)
		if !found {
			t.Fatalf("key '%s' not found after bulk insert", key)
		}
		if val != i {
			t.Fatalf("key '%s': expected %d, got %v", key, i, val)
		}
	}

	if hm.Size() != 32 {
		t.Fatalf("expected size 32, got %d", hm.Size())
	}
}

func TestDeleteFromChain(t *testing.T) {
	var hm HashMap

	for i := 0; i < 32; i++ {
		key := string(rune('A' + i))
		hm.Set(key, i)
	}

	// Delete some keys and verify the rest remain intact
	hm.Delete("A")
	hm.Delete("P")

	if hm.Size() != 30 {
		t.Fatalf("expected size 30, got %d", hm.Size())
	}

	_, found := hm.Get("A")
	if found {
		t.Fatal("expected 'A' to be deleted")
	}

	val, found := hm.Get("B")
	if !found || val != 1 {
		t.Fatalf("expected 'B' to still be present with value 1, got %v, %v", val, found)
	}
}
