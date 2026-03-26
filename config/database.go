package config

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal("Gagal membuat folder data:", err)
	}

	var err error
	DB, err = sql.Open("sqlite3", "./data/ussd858.db")
	if err != nil {
		log.Fatal("Gagal membuka database:", err)
	}

	createTables()
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			nomor      TEXT UNIQUE NOT NULL,
			pulsa      REAL DEFAULT 50000,
			kuota      REAL DEFAULT 5.0,
			masa_aktif TEXT DEFAULT '2025-12-31'
		)`,
		`CREATE TABLE IF NOT EXISTS transaksi (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			nomor      TEXT NOT NULL,
			jenis      TEXT NOT NULL,
			keterangan TEXT NOT NULL,
			jumlah     REAL NOT NULL,
			waktu      DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatal("Gagal membuat tabel:", err)
		}
	}
}
