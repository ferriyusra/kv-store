# 🗄️ In-Memory Key-Value Store

Proyek ini adalah implementasi Key-Value Store sederhana menggunakan **HashMap dari nol** — tanpa menggunakan built-in `map` dari Go.

Dibuat untuk memahami konteks dari :
- Data structures (HashMap, Linked List)
- Hashing function & collision handling
- Memory management
- TTL (Time To Live) dengan lazy deletion

---

## 🎯 Mengapa Proyek Ini Dibuat?

Terinspirasi dari challenge: membangun versi sederhana dari database key-value (mirip Redis) untuk memperdalam pemahaman tentang bagaimana struktur data bekerja di balik layar — bukan sekadar menggunakan built-in `map`, tapi membangunnya dari nol.

---

## 🏗️ Struktur Proyek

```
kv-store/
├── main.go              ← CLI REPL (Read-Eval-Print Loop)
├── store/
│   ├── hashmap.go       ← HashMap dari scratch + collision chaining
│   ├── hashmap_test.go  ← Unit test untuk HashMap
│   ├── store.go         ← KV Store logic (SET, GET, DEL, TTL)
│   └── store_test.go    ← Unit test untuk KVStore
└── Readme.md
```

---

## ▶️ Cara Menjalankan

```bash
go run main.go
```

## 🧪 Menjalankan Test

```bash
go test ./store/ -v
```

---

## 📋 Perintah CLI

| Perintah                   | Deskripsi                          |
|----------------------------|------------------------------------|
| `SET <key> <value>`        | Simpan data                        |
| `GET <key>`                | Ambil data                         |
| `DEL <key>`                | Hapus data                         |
| `SETEX <key> <detik> <val>`| Simpan dengan waktu kadaluarsa     |
| `TTL <key>`                | Cek sisa waktu TTL                 |
| `KEYS`                     | Tampilkan semua key aktif          |
| `SIZE`                     | Jumlah key tersimpan               |
| `EXIT`                     | Keluar                             |

---

## ⚙️ Keputusan Teknis

### Mengapa HashMap?
Array/list biasa membutuhkan O(n) untuk pencarian — semakin banyak data, semakin lambat.
HashMap menggunakan hashing function untuk langsung menuju slot memori yang tepat: **O(1) rata-rata**.

### Hashing Function (djb2)
```
hash = 5381
untuk setiap karakter: hash = hash * 33 + nilai_karakter
index = hash % jumlah_bucket
```

### Collision Handling: Chaining
Jika dua key menghasilkan index yang sama, keduanya disimpan dalam **linked list** di bucket yang sama. Saat `GET`, program menelusuri list sampai menemukan key yang cocok.

### TTL: Lazy Deletion
Saat `GET` dipanggil, program mengecek apakah data sudah expired. Jika ya, data dihapus saat itu juga — tidak perlu background process.

### Trade-off & Limitasi
- **Fixed bucket size** — `BUCKET_SIZE = 16` cocok untuk demo; production perlu **dynamic resizing** saat load factor tinggi agar performa tetap O(1)
- **Lazy deletion** — hemat CPU karena tidak perlu background goroutine, tapi data expired masih makan memori sampai diakses via `GET` atau `KEYS`
- **Tidak thread-safe** — belum ada `sync.Mutex` atau mekanisme locking, sehingga belum aman untuk concurrent access (misalnya dari multiple goroutine)
- **Hash function sederhana** — djb2 mudah dipahami dan cukup untuk demo, tapi distribusinya kurang optimal dibanding fungsi seperti FNV atau MurmurHash yang lebih cocok untuk production