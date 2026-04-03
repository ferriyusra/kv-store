package store

import (
	"fmt"
	"time"
)

// entry menyimpan value beserta waktu kadaluarsa (opsional).
// Jika expiresAt nil, berarti key tidak memiliki TTL (permanen).
type entry struct {
	value     string
	expiresAt *time.Time
}

// KVStore adalah layer di atas HashMap yang menambahkan fitur:
//   - Penyimpanan value bertipe string
//   - TTL (Time To Live) dengan lazy deletion
//   - Filtering key yang sudah expired pada operasi Keys dan Size
type KVStore struct {
	data HashMap
}

// Set menyimpan pasangan key-value tanpa TTL (permanen).
// Jika key sudah ada, value akan di-overwrite.
func (kv *KVStore) Set(key, value string) {
	kv.data.Set(key, &entry{
		value:     value,
		expiresAt: nil,
	})
}

// SetEx menyimpan pasangan key-value dengan TTL dalam satuan detik.
// Setelah TTL habis, key akan dihapus secara lazy saat diakses via Get atau Keys.
func (kv *KVStore) SetEx(key, value string, ttlSeconds int) {
	expiry := time.Now().Add(time.Duration(ttlSeconds) * time.Second)
	kv.data.Set(key, &entry{
		value:     value,
		expiresAt: &expiry,
	})
}

// Get mengambil value berdasarkan key.
// Jika key sudah expired, data akan dihapus (lazy deletion) dan mengembalikan error.
// Mengembalikan error juga jika key tidak ditemukan.
func (kv *KVStore) Get(key string) (string, error) {
	raw, found := kv.data.Get(key)
	if !found {
		return "", fmt.Errorf("(nil) key '%s' not found", key)
	}

	e := raw.(*entry)

	if e.expiresAt != nil && time.Now().After(*e.expiresAt) {
		kv.data.Delete(key)
		return "", fmt.Errorf("(nil) key '%s' is expired", key)
	}

	return e.value, nil
}

// Delete menghapus key dari store.
// Mengembalikan error jika key tidak ditemukan.
func (kv *KVStore) Delete(key string) error {
	deleted := kv.data.Delete(key)
	if !deleted {
		return fmt.Errorf("key '%s' not found", key)
	}
	return nil
}

// TTL mengembalikan sisa waktu hidup key dalam format string:
//   - "(nil) key not found" jika key tidak ada
//   - "-1 (not found TTL)" jika key permanen (tanpa TTL)
//   - "0 (is expired)" jika key sudah kadaluarsa
//   - "N seconds remaining" jika key masih aktif
func (kv *KVStore) TTL(key string) string {
	raw, found := kv.data.Get(key)
	if !found {
		return "(nil) key not found"
	}

	e := raw.(*entry)
	if e.expiresAt == nil {
		return "-1 (not found TTL)"
	}
	remaining := time.Until(*e.expiresAt)
	if remaining <= 0 {
		return "0 (is expired)"
	}
	return fmt.Sprintf("%.0f seconds remaining", remaining.Seconds())
}

// Keys mengembalikan semua key yang masih aktif (belum expired).
// Key yang sudah melewati waktu kadaluarsa akan di-filter dari hasil.
func (kv *KVStore) Keys() []string {
	allKeys := kv.data.Keys()
	activeKeys := []string{}
	for _, k := range allKeys {
		raw, _ := kv.data.Get(k)
		e := raw.(*entry)
		if e.expiresAt == nil || time.Now().Before(*e.expiresAt) {
			activeKeys = append(activeKeys, k)
		}
	}
	return activeKeys
}

// Size mengembalikan jumlah key aktif (belum expired) yang tersimpan.
func (kv *KVStore) Size() int {
	return len(kv.Keys())
}
 