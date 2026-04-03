// Package store menyediakan implementasi in-memory key-value store
// menggunakan HashMap yang dibangun dari nol (tanpa built-in map Go).
//
// HashMap menggunakan fixed-size bucket array dengan collision resolution
// berbasis chaining (linked list). KVStore membungkus HashMap dan menambahkan
// fitur TTL (Time To Live) dengan mekanisme lazy deletion.
package store

// BUCKET_SIZE adalah jumlah bucket tetap pada HashMap.
// Nilai kecil (16) cocok untuk demo; untuk production perlu dynamic resizing.
const BUCKET_SIZE = 16

// Node merepresentasikan satu entry dalam linked list pada sebuah bucket.
// Digunakan untuk collision chaining ketika beberapa key di-hash ke bucket yang sama.
type Node struct {
	Key   string
	Value interface{}
	Next  *Node
}

// HashMap adalah struktur data hash table dengan fixed-size bucket array.
// Collision ditangani menggunakan chaining (linked list per bucket).
// Kompleksitas rata-rata: Set O(1), Get O(1), Delete O(1).
type HashMap struct {
	buckets [BUCKET_SIZE]*Node
	size    int
}

// hashFunction mengkonversi string key menjadi index bucket menggunakan
// algoritma djb2 (hash = hash * 33 + char). Hasilnya di-modulo dengan
// BUCKET_SIZE agar sesuai dengan range bucket yang tersedia.
func hashFunction(key string) int {
	hash := 5381
	for _, ch := range key {
		hash = ((hash << 5) + hash) + int(ch)
	}

	if hash < 0 {
		hash = -hash
	}
	return hash % BUCKET_SIZE
}

// Set menyimpan pasangan key-value ke dalam HashMap.
// Jika key sudah ada, value akan di-update tanpa menambah size.
// Jika key belum ada, node baru ditambahkan di awal linked list (prepend).
func (hm *HashMap) Set(key string, value interface{}) {
	index := hashFunction(key)
	head := hm.buckets[index]

	current := head
	for current != nil {
		if current.Key == key {
			current.Value = value
			return
		}
		current = current.Next
	}

	newNode := &Node{
		Key:   key,
		Value: value,
		Next:  head,
	}
	hm.buckets[index] = newNode
	hm.size++
}

// Get mengambil value berdasarkan key.
// Mengembalikan value dan true jika ditemukan, atau nil dan false jika tidak.
func (hm *HashMap) Get(key string) (interface{}, bool) {
	index := hashFunction(key)
	current := hm.buckets[index]

	for current != nil {
		if current.Key == key {
			return current.Value, true
		}
		current = current.Next
	}
	return nil, false
}

// Delete menghapus key dari HashMap.
// Mengembalikan true jika key berhasil dihapus, false jika key tidak ditemukan.
func (hm *HashMap) Delete(key string) bool {
	index := hashFunction(key)
	current := hm.buckets[index]
	var prev *Node

	for current != nil {
		if current.Key == key {
			if prev == nil {
				hm.buckets[index] = current.Next
			} else {
				prev.Next = current.Next
			}
			hm.size--
			return true
		}
		prev = current
		current = current.Next
	}
	return false
}

// Keys mengembalikan slice berisi semua key yang tersimpan di HashMap.
// Urutan key tidak dijamin konsisten.
func (hm *HashMap) Keys() []string {
	keys := []string{}
	for _, bucket := range hm.buckets {
		current := bucket
		for current != nil {
			keys = append(keys, current.Key)
			current = current.Next
		}
	}

	return keys
}

// Size mengembalikan jumlah key yang tersimpan di HashMap.
func (hm *HashMap) Size() int {
	return hm.size
}