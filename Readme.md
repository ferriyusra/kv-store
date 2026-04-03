# 🗄️ In-Memory Key-Value Store

A simple Key-Value Store implementation using a **HashMap built from scratch** — without using Go's built-in `map`.

Built to understand the concepts of:
- Data structures (HashMap, Linked List)
- Hashing function & collision handling
- Memory management
- TTL (Time To Live) with lazy deletion

---

## 🎯 Why This Project?

Inspired by a challenge: build a simplified version of a key-value database (similar to Redis) to deepen understanding of how data structures work under the hood — not just using a built-in `map`, but building one from scratch.

---

## 🏗️ Project Structure

```
kv-store/
├── main.go              ← CLI REPL (Read-Eval-Print Loop)
├── store/
│   ├── hashmap.go       ← HashMap from scratch + collision chaining
│   ├── hashmap_test.go  ← Unit tests for HashMap
│   ├── store.go         ← KV Store logic (SET, GET, DEL, TTL)
│   └── store_test.go    ← Unit tests for KVStore
└── Readme.md
```

---

## ▶️ Getting Started

```bash
go run main.go
```

## 🧪 Running Tests

```bash
go test ./store/ -v
```

---

## 📋 CLI Commands

| Command                    | Description                        |
|----------------------------|------------------------------------|
| `SET <key> <value>`        | Store data                         |
| `GET <key>`                | Retrieve data                      |
| `DEL <key>`                | Delete data                        |
| `SETEX <key> <sec> <val>`  | Store with expiration (in seconds) |
| `TTL <key>`                | Check remaining TTL                |
| `KEYS`                     | Display all active keys            |
| `SIZE`                     | Number of stored keys              |
| `EXIT`                     | Exit the program                   |

---

## ⚙️ Technical Decisions

### Why HashMap?
A regular array/list requires O(n) for lookups — the more data, the slower it gets.
A HashMap uses a hashing function to jump directly to the right memory slot: **O(1) on average**.

### Hashing Function (djb2)
```
hash = 5381
for each character: hash = hash * 33 + char_value
index = hash % bucket_count
```

### Collision Handling: Chaining
When two keys hash to the same index, both are stored in a **linked list** within the same bucket. On `GET`, the program traverses the list until it finds the matching key.

### TTL: Lazy Deletion
When `GET` is called, the program checks whether the data has expired. If so, it is deleted on the spot — no background process needed.

### Trade-offs & Limitations
- **Fixed bucket size** — `BUCKET_SIZE = 16` is suitable for demo purposes; production would need **dynamic resizing** when the load factor is high to maintain O(1) performance
- **Lazy deletion** — saves CPU since no background goroutine is needed, but expired data still occupies memory until accessed via `GET` or `KEYS`
- **Not thread-safe** — no `sync.Mutex` or locking mechanism, so it's not safe for concurrent access (e.g., from multiple goroutines)
- **Simple hash function** — djb2 is easy to understand and sufficient for demo purposes, but its distribution is less optimal compared to functions like FNV or MurmurHash which are more suited for production