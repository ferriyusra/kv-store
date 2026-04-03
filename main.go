// Package main menyediakan CLI REPL (Read-Eval-Print Loop) untuk
// berinteraksi dengan in-memory key-value store.
//
// Jalankan dengan: go run main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"kv-store/store"
)

// printHelp menampilkan daftar perintah yang tersedia beserta format penggunaannya.
func printHelp() {
	fmt.Println(`
╔══════════════════════════════════════════╗
║       In-Memory Key-Value Store          ║
║       Built with HashMap from scratch    ║
╚══════════════════════════════════════════╝

Available commands:
SET <key> <value> → Save data
GET <key> → Retrieve data
DEL <key> → Delete data
SETEX <key> <second> <val> → Save with TTL
TTL <key> → Check remaining TTL time
KEYS → Display all keys
SIZE → Number of stored keys
HELP → Display help
EXIT → Exit
`)
}

func main() {
	kv := &store.KVStore{}
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("🗄️ KV Store is ready to use. Type HELP for assistance.")
	fmt.Print("> ")

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			fmt.Print("> ")
			continue
		}

		parts := strings.Fields(input)
		cmd := strings.ToUpper(parts[0])

		switch cmd {

		case "SET":
			if len(parts) < 3 {
				fmt.Println("❌ Use: SET <key> <value>")
			} else {
				value := strings.Join(parts[2:], " ")
				kv.Set(parts[1], value)
				fmt.Println("✅ OK")
			}

		case "GET":
			if len(parts) < 2 {
				fmt.Println("❌ Use: GET <key>")
			} else {
				val, err := kv.Get(parts[1])
				if err != nil {
					fmt.Println("❌", err)
				} else {
					fmt.Printf("✅ \"%s\"\n", val)
				}
			}

		case "DEL":
			if len(parts) < 2 {
				fmt.Println("❌ Use: DEL <key>")
			} else {
				err := kv.Delete(parts[1])
				if err != nil {
					fmt.Println("❌", err)
				} else {
					fmt.Println("✅ Terhapus")
				}
			}

		case "SETEX":
			if len(parts) < 4 {
				fmt.Println("❌ Use: SETEX <key> <detik> <value>")
			} else {
				ttl, err := strconv.Atoi(parts[2])
				if err != nil {
					fmt.Println("❌ TTL harus berupa angka")
				} else {
					value := strings.Join(parts[3:], " ")
					kv.SetEx(parts[1], value, ttl)
					fmt.Printf("✅ OK (kadaluarsa dalam %d detik)\n", ttl)
				}
			}

		case "TTL":
			if len(parts) < 2 {
				fmt.Println("❌ Use: TTL <key>")
			} else {
				fmt.Println("⏱ ", kv.TTL(parts[1]))
			}

		case "KEYS":
			keys := kv.Keys()
			if len(keys) == 0 {
				fmt.Println("(empty)")
			} else {
				for i, k := range keys {
					fmt.Printf("  %d) %s\n", i+1, k)
				}
			}

		case "SIZE":
			fmt.Printf("📦 Total key: %d\n", kv.Size())

		case "HELP":
			printHelp()

		case "EXIT", "QUIT":
			fmt.Println("👋 See you!")
			os.Exit(0)

		default:
			fmt.Printf("❌ Command '%s' unknown. Type HELP.\n", cmd)
		}

		fmt.Print("> ")
	}
}